use clap::{Args, Parser, Subcommand};
use intent::{
    graph::Repository,
    model::{self, Direction, EntityType, Finding, Location, Relation},
    store::{self, LoadMode},
};
use serde_json::{Value, json};
use std::{
    io::{self, Write},
    path::PathBuf,
    process::ExitCode,
};

#[derive(Parser)]
#[command(
    version,
    about = "Read-only queries and validation for a Markdown specification graph"
)]
struct Cli {
    /// Specification directory; otherwise discover .intent in this directory or an ancestor
    #[arg(long, global = true, value_name = "DIRECTORY")]
    root: Option<PathBuf>,
    /// Indent the JSON response
    #[arg(long, global = true)]
    pretty: bool,
    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    /// Describe entity types, allowed relationships, and validation boundaries
    Ontology,
    /// List or search entities; metadata-only unless --text or --body is used
    #[command(visible_alias = "list")]
    Query {
        #[arg(long = "type", value_enum)]
        kind: Option<EntityType>,
        /// Case-insensitive terms; every term must occur in ID, title, or body
        #[arg(long)]
        text: Option<String>,
        /// Include the original Markdown body in each result
        #[arg(long)]
        body: bool,
    },
    /// Read an entity, including its original Markdown body
    Get { id: String },
    /// Outgoing typed relationships and local Markdown references
    Refs(RelationArgs),
    /// Incoming typed relationships and local Markdown references
    Backlinks(RelationArgs),
    /// Gather a bounded neighborhood, reporting omitted frontier edges
    Traverse {
        id: String,
        #[arg(long, value_enum, default_value = "both")]
        direction: Direction,
        #[arg(long, value_enum, value_delimiter = ',')]
        relation: Vec<Relation>,
        #[arg(long, default_value_t = 2)]
        depth: usize,
    },
    /// Validate graph invariants, file references, and authored JSON Schema contracts
    Validate,
}

#[derive(Args)]
struct RelationArgs {
    id: String,
    /// Restrict edge kinds; repeat or use comma-separated values
    #[arg(long, value_enum, value_delimiter = ',')]
    relation: Vec<Relation>,
}

impl Command {
    fn name(&self) -> &'static str {
        match self {
            Self::Ontology => "ontology",
            Self::Query { .. } => "query",
            Self::Get { .. } => "get",
            Self::Refs(_) => "refs",
            Self::Backlinks(_) => "backlinks",
            Self::Traverse { .. } => "traverse",
            Self::Validate => "validate",
        }
    }

    fn load_mode(&self) -> LoadMode {
        match self {
            Self::Ontology | Self::Get { .. } => LoadMode::Metadata,
            Self::Query {
                text: None,
                body: false,
                ..
            } => LoadMode::Metadata,
            Self::Refs(arguments) | Self::Backlinks(arguments)
                if !arguments.relation.is_empty()
                    && !arguments.relation.contains(&Relation::Reference) =>
            {
                LoadMode::Metadata
            }
            _ => LoadMode::Full,
        }
    }
}

fn run(cli: &Cli) -> (Value, u8) {
    let command = cli.command.name();
    if matches!(cli.command, Command::Ontology) {
        return (
            json!({"version": 2, "command": command, "ok": true, "complete": true,
            "root": null, "scope": {"mode": "ontology"}, "coverage": null,
            "data": model::ontology(), "findings": []}),
            0,
        );
    }
    let root = match store::discover(cli.root.as_deref()) {
        Ok(root) => root,
        Err(error) => {
            return (
                json!({"version": 2, "command": command, "ok": false, "complete": false,
            "root": cli.root.as_deref().map(store::path_text), "scope": {"mode": "repository"}, "coverage": null, "data": null,
            "findings": [Finding::error("root", error.to_string(), Location::new(".", 1))]}),
                2,
            );
        }
    };
    let mut repository = Repository::load(root, cli.command.load_mode());
    let result: Result<(Value, Value, bool), String> = match &cli.command {
        Command::Ontology => unreachable!(),
        Command::Query { kind, text, body } => {
            let terms: Vec<String> = text
                .as_deref()
                .unwrap_or("")
                .split_whitespace()
                .map(str::to_lowercase)
                .collect();
            let mut entities: Vec<_> = repository
                .documents
                .iter()
                .filter(|document| {
                    if kind.is_some_and(|kind| kind != document.metadata.kind) {
                        return false;
                    }
                    if terms.is_empty() {
                        return true;
                    }
                    let haystack = format!(
                        "{}\n{}\n{}",
                        document.metadata.id,
                        document.metadata.title,
                        document.body.as_deref().unwrap_or("")
                    )
                    .to_lowercase();
                    terms.iter().all(|term| haystack.contains(term))
                })
                .map(|document| document.projection(*body))
                .collect();
            entities.sort_by(|a, b| {
                (a["id"].as_str(), a["path"].as_str()).cmp(&(b["id"].as_str(), b["path"].as_str()))
            });
            Ok((
                json!({"entities": entities}),
                json!({"mode": "repository", "type": kind, "text": text}),
                false,
            ))
        }
        Command::Get { id } => repository.resolve(id).and_then(|index| {
            // Like ticket's selected-body loading: other bodies stay unopened.
            match store::read(
                &repository.root,
                &repository.documents[index].path,
                LoadMode::Full,
            ) {
                Ok(document) if document.body_finding.is_some() => {
                    repository.findings.extend(document.body_finding);
                    Err("Could not read the selected entity body".into())
                }
                Ok(document) if document.metadata == repository.documents[index].metadata => Ok((
                    json!({"entity": document.projection(true)}),
                    json!({"mode": "entity", "root_id": id}),
                    false,
                )),
                Ok(_) => Err("Entity metadata changed during the command; retry the query".into()),
                Err(finding) => {
                    repository.findings.push(*finding);
                    Err("Could not read the selected entity body".into())
                }
            }
        }),
        Command::Refs(arguments) | Command::Backlinks(arguments) => {
            let direction = if matches!(cli.command, Command::Refs(_)) {
                Direction::Out
            } else {
                Direction::In
            };
            repository.resolve(&arguments.id).map(|index| (
                repository.references(index, direction, &arguments.relation),
                json!({"mode": "edges", "root_id": arguments.id, "direction": direction, "relations": arguments.relation}), false))
        }
        Command::Traverse {
            id,
            direction,
            relation,
            depth,
        } => repository.resolve(id).map(|index| {
            let data = repository.traverse(index, *direction, relation, *depth);
            let truncated = data["truncated"].as_bool().unwrap();
            (
                data,
                json!({"mode": "neighborhood", "root_id": id, "direction": direction,
                "relations": relation, "depth": depth, "truncated": truncated}),
                truncated,
            )
        }),
        Command::Validate => {
            repository.validate_contracts();
            let errors = repository.errors();
            Ok((
                json!({"valid": errors == 0, "errors": errors, "entities": repository.documents.len(), "edges": repository.edges.len(),
                    "schemas": repository.schema_checks}),
                json!({"mode": "repository", "semantic_review": false}),
                false,
            ))
        }
    };
    let (data, scope, truncated, ok, mut exit) = match result {
        Ok((data, scope, truncated)) => (data, scope, truncated, true, 0),
        Err(message) => {
            repository
                .findings
                .push(Finding::error("query", message, Location::new(".", 1)));
            (Value::Null, json!({"mode": "query"}), false, false, 2)
        }
    };
    let valid = repository.errors() == 0;
    let ok = if matches!(cli.command, Command::Validate) {
        valid
    } else {
        ok
    };
    if matches!(cli.command, Command::Validate) && !valid {
        exit = 1;
    }
    (
        json!({"version": 2, "command": command, "ok": ok, "complete": ok && valid && !truncated,
        "root": store::path_text(&repository.root), "scope": scope, "coverage": repository.coverage(),
        "data": data, "findings": repository.findings}),
        exit,
    )
}

fn main() -> ExitCode {
    let cli = Cli::parse();
    let (response, exit) = run(&cli);
    let stdout = io::stdout();
    let mut output = stdout.lock();
    let written = if cli.pretty {
        serde_json::to_writer_pretty(&mut output, &response)
    } else {
        serde_json::to_writer(&mut output, &response)
    };
    if let Err(error) = written {
        if error.io_error_kind() == Some(io::ErrorKind::BrokenPipe) {
            return ExitCode::SUCCESS;
        }
        eprintln!("Could not write response: {error}");
        return ExitCode::from(2);
    }
    if let Err(error) = writeln!(output)
        && error.kind() != io::ErrorKind::BrokenPipe
    {
        eprintln!("Could not write response: {error}");
        return ExitCode::from(2);
    }
    ExitCode::from(exit)
}
