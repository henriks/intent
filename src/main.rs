use clap::{Args, Parser, Subcommand};
use intent::{
    graph::Repository,
    model::{Direction, EntityType, Finding, Location, Relation},
    store::{self, LoadMode},
};
use serde_json::{Value, json};
use std::{io, path::PathBuf, process::ExitCode};

mod output;

#[derive(Parser)]
#[command(
    version,
    about = "Read-only inspection and validation of a Markdown specification graph"
)]
struct Cli {
    /// Specification directory; otherwise discover specs in this directory or an ancestor
    #[arg(long, global = true, value_name = "DIRECTORY")]
    root: Option<PathBuf>,
    /// Return the structured v2 JSON response instead of concise text
    #[arg(long, global = true)]
    json: bool,
    /// Indent JSON output (requires --json)
    #[arg(long, global = true, requires = "json")]
    pretty: bool,
    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    /// Open the read-only graph tree and rendered Markdown reader
    #[command(
        long_about = "Open the read-only graph tree and rendered Markdown reader.\n\nRoots are grouped by entity type. Expand entries to follow labeled graph relationships. Requires an interactive terminal; --json and --pretty do not apply.\n\nKeys: arrows or j/k move, h/l fold/expand, Tab changes pane, u/d or PageUp/PageDown scroll, ! shows findings, r reloads, q or Ctrl-C quits."
    )]
    Browse {
        /// Use a light background and code theme
        #[arg(long)]
        light: bool,
    },
    /// List or search entities; metadata-only unless --text or --body is used
    List {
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
    Backlinks(BacklinkArgs),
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

#[derive(Args)]
struct BacklinkArgs {
    /// Target entity ID; use --file to select a physical file instead
    #[arg(required_unless_present = "file", conflicts_with = "file")]
    id: Option<String>,
    /// Target file path, relative to the working directory; Markdown references only
    #[arg(long, value_name = "PATH")]
    file: Option<PathBuf>,
    /// Restrict edge kinds for an entity ID; repeat or use comma-separated values
    #[arg(long, value_enum, value_delimiter = ',', conflicts_with = "file")]
    relation: Vec<Relation>,
}

impl Command {
    fn name(&self) -> &'static str {
        match self {
            Self::Browse { .. } => "browse",
            Self::List { .. } => "list",
            Self::Get { .. } => "get",
            Self::Refs(_) => "refs",
            Self::Backlinks(_) => "backlinks",
            Self::Traverse { .. } => "traverse",
            Self::Validate => "validate",
        }
    }

    fn load_mode(&self) -> LoadMode {
        match self {
            Self::Get { .. } => LoadMode::Metadata,
            Self::List {
                text: None,
                body: false,
                ..
            } => LoadMode::Metadata,
            Self::Refs(arguments)
                if !arguments.relation.is_empty()
                    && !arguments.relation.contains(&Relation::Reference) =>
            {
                LoadMode::Metadata
            }
            Self::Backlinks(arguments)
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
        Command::Browse { .. } => unreachable!("interactive reader dispatched before CLI responses"),
        Command::List { kind, text, body } => {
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
                Ok(_) => Err("Entity metadata changed during the command; retry the operation".into()),
                Err(finding) => {
                    repository.findings.push(*finding);
                    Err("Could not read the selected entity body".into())
                }
            }
        }),
        Command::Refs(arguments) => {
            repository.resolve(&arguments.id).map(|index| (
                repository.references(index, Direction::Out, &arguments.relation),
                json!({"mode": "edges", "root_id": arguments.id, "direction": "out", "relations": arguments.relation}), false))
        }
        Command::Backlinks(arguments) => {
            if let Some(file) = &arguments.file {
                repository.file_backlinks(file).map(|data| {
                    let scope = json!({"mode": "edges", "file": data["file"], "direction": "in", "relations": ["reference"]});
                    (data, scope, false)
                })
            } else {
                let id = arguments.id.as_deref().expect("clap requires an ID or --file");
                repository.resolve(id).map(|index| (
                    repository.references(index, Direction::In, &arguments.relation),
                    json!({"mode": "edges", "root_id": id, "direction": "in", "relations": arguments.relation}), false))
            }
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
                .push(Finding::error("lookup", message, Location::new(".", 1)));
            (Value::Null, json!({"mode": "lookup"}), false, false, 2)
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
    if let Command::Browse { light } = cli.command {
        if cli.json || cli.pretty {
            eprintln!("intent browse is interactive and does not support --json or --pretty");
            return ExitCode::from(2);
        }
        return match intent::browser::run(cli.root.as_deref(), light) {
            Ok(()) => ExitCode::SUCCESS,
            Err(error) => {
                eprintln!("{error}");
                ExitCode::from(2)
            }
        };
    }
    let (response, exit) = run(&cli);
    let stdout = io::stdout();
    let mut output = stdout.lock();
    if let Err(error) = output::write(&mut output, &response, cli.json, cli.pretty) {
        if error.kind() == io::ErrorKind::BrokenPipe {
            return ExitCode::SUCCESS;
        }
        eprintln!("Could not write response: {error}");
        return ExitCode::from(2);
    }
    ExitCode::from(exit)
}
