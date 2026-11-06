use crate::{
    markdown::{self, Markdown},
    model::{Finding, Location, Metadata},
};
use std::{
    collections::BTreeMap,
    env, fs,
    io::{self, BufRead, BufReader, Read},
    path::{Path, PathBuf},
};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum LoadMode {
    Metadata,
    Full,
}

pub const ENTRY_POINT: &str = "README.md";

/// A narrative page, without entity metadata or an ID.
pub struct EntryPoint {
    pub path: PathBuf,
    pub body: Option<String>,
    pub markdown: Markdown,
}

impl EntryPoint {
    pub fn location(&self, offset: usize) -> Location {
        let prefix = &self.body.as_deref().unwrap_or("")[..offset];
        Location {
            path: ENTRY_POINT.into(),
            line: prefix.bytes().filter(|&byte| byte == b'\n').count() + 1,
            column: prefix
                .rfind('\n')
                .map_or(offset + 1, |index| offset - index),
            field: None,
        }
    }
}

fn read_entry_point(path: PathBuf, mode: LoadMode, findings: &mut Vec<Finding>) -> EntryPoint {
    let body = if mode == LoadMode::Full {
        match fs::read_to_string(&path) {
            Ok(body) => Some(body),
            Err(error) => {
                findings.push(Finding::error(
                    "read_file",
                    error.to_string(),
                    Location::new(ENTRY_POINT, 1),
                ));
                None
            }
        }
    } else {
        None
    };
    let markdown = body.as_deref().map(markdown::inspect).unwrap_or_default();
    EntryPoint {
        path,
        body,
        markdown,
    }
}

#[derive(Debug)]
pub struct Document {
    pub metadata: Metadata,
    pub path: PathBuf,
    pub relative_path: String,
    pub body: Option<String>,
    pub body_finding: Option<Finding>,
    pub markdown: Markdown,
    pub body_line: usize,
    fields: BTreeMap<String, usize>,
    line_starts: Vec<usize>,
}

impl Document {
    pub fn location(&self, field: &str) -> Location {
        Location {
            path: self.relative_path.clone(),
            line: *self.fields.get(field).unwrap_or(&2),
            column: 1,
            field: Some(field.into()),
        }
    }

    pub fn body_location(&self, offset: usize) -> Location {
        let line = self
            .line_starts
            .partition_point(|&start| start <= offset)
            .saturating_sub(1);
        Location {
            path: self.relative_path.clone(),
            line: self.body_line + line,
            column: offset - self.line_starts[line] + 1,
            field: None,
        }
    }

    pub fn projection(&self, body: bool) -> serde_json::Value {
        let mut value = serde_json::to_value(&self.metadata).unwrap();
        value["path"] = self.relative_path.clone().into();
        if body {
            value["body"] = self.body.as_deref().into();
        }
        value
    }
}

pub fn discover(explicit: Option<&Path>) -> io::Result<PathBuf> {
    if let Some(root) = explicit {
        return directory(root);
    }
    if let Some(root) = env::var_os("INTENT_ROOT").filter(|value| !value.is_empty()) {
        return directory(Path::new(&root));
    }
    let current = env::current_dir()?;
    for ancestor in current.ancestors() {
        let candidate = ancestor.join("specs");
        if candidate.is_dir() {
            return directory(&candidate);
        }
    }
    Err(io::Error::new(
        io::ErrorKind::NotFound,
        "No specs directory found; use --root <specification-directory>",
    ))
}

fn directory(path: &Path) -> io::Result<PathBuf> {
    let root = path.canonicalize()?;
    if !root.is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "Specification root must be a directory",
        ));
    }
    Ok(root)
}

#[derive(Default)]
pub struct Files {
    pub documents: Vec<PathBuf>,
    pub schemas: Vec<PathBuf>,
    pub entry_point: Option<EntryPoint>,
}

pub fn is_schema_file(path: &Path) -> bool {
    path.file_name().is_some_and(|name| {
        [b".schema.json".as_slice(), b".schema.yaml", b".schema.yml"]
            .iter()
            .any(|suffix| name.as_encoded_bytes().ends_with(suffix))
    })
}

pub fn scan(root: &Path, mode: LoadMode, findings: &mut Vec<Finding>) -> Files {
    let mut directories = vec![root.to_path_buf()];
    let mut paths = Files::default();
    while let Some(directory) = directories.pop() {
        let entries = match fs::read_dir(&directory) {
            Ok(entries) => entries,
            Err(error) => {
                findings.push(Finding::error(
                    "read_directory",
                    error.to_string(),
                    Location::new(&display_path(root, &directory), 1),
                ));
                continue;
            }
        };
        for entry in entries {
            let entry = match entry {
                Ok(entry) => entry,
                Err(error) => {
                    findings.push(Finding::error(
                        "read_directory",
                        error.to_string(),
                        Location::new(&display_path(root, &directory), 1),
                    ));
                    continue;
                }
            };
            let path = entry.path();
            let kind = match entry.file_type() {
                Ok(kind) => kind,
                Err(error) => {
                    findings.push(Finding::error(
                        "read_file",
                        error.to_string(),
                        Location::new(&display_path(root, &path), 1),
                    ));
                    continue;
                }
            };
            if kind.is_symlink() {
                findings.push(Finding::error(
                    "symlink",
                    "Specification discovery does not follow symbolic links",
                    Location::new(&display_path(root, &path), 1),
                ));
            } else if kind.is_dir() {
                directories.push(path);
            } else if kind.is_file() && path == root.join(ENTRY_POINT) {
                paths.entry_point = Some(read_entry_point(path, mode, findings));
            } else if kind.is_file() && path.extension().is_some_and(|extension| extension == "md")
            {
                paths.documents.push(path);
            } else if kind.is_file() && is_schema_file(&path) {
                paths.schemas.push(path);
            }
        }
    }
    paths.documents.sort();
    paths.schemas.sort();
    if paths.entry_point.is_none() {
        findings.push(Finding::error(
            "entry_point",
            "Missing specification entry point; add README.md at the specification root",
            Location::new(ENTRY_POINT, 1),
        ));
    }
    paths
}

pub fn display_path(root: &Path, path: &Path) -> String {
    path_text(path.strip_prefix(root).unwrap_or(path))
}

pub fn path_text(path: &Path) -> String {
    let display = path.to_string_lossy();
    if std::path::MAIN_SEPARATOR == '\\' {
        display.replace('\\', "/")
    } else {
        display.into_owned()
    }
}

pub fn read(root: &Path, path: &Path, mode: LoadMode) -> Result<Document, Box<Finding>> {
    let relative_path = display_path(root, path);
    let mut reader = BufReader::with_capacity(
        1024,
        fs::File::open(path).map_err(|e| {
            Finding::error("read_file", e.to_string(), Location::new(&relative_path, 1))
        })?,
    );
    let mut line = String::new();
    reader.read_line(&mut line).map_err(|e| {
        Finding::error("read_file", e.to_string(), Location::new(&relative_path, 1))
    })?;
    if line.trim_start_matches('\u{feff}').trim_end() != "---" {
        return Err(Finding::error(
            "front_matter",
            "Expected leading YAML front matter delimited by ---",
            Location::new(&relative_path, 1),
        )
        .into());
    }
    let mut header = String::new();
    let mut fields = BTreeMap::new();
    let mut line_number = 1;
    loop {
        line.clear();
        let count = reader.read_line(&mut line).map_err(|e| {
            Finding::error(
                "read_file",
                e.to_string(),
                Location::new(&relative_path, line_number + 1),
            )
        })?;
        line_number += 1;
        if count == 0 {
            return Err(Finding::error(
                "front_matter",
                "Unterminated YAML front matter",
                Location::new(&relative_path, 1),
            )
            .into());
        }
        if line.trim_end() == "---" {
            break;
        }
        if !line.starts_with(char::is_whitespace)
            && let Some((key, _)) = line.split_once(':')
        {
            fields.insert(
                key.trim().trim_matches(['\'', '"']).to_string(),
                line_number,
            );
        }
        header.push_str(&line);
    }
    let options = serde_saphyr::options! {
        // Preserve the schema's string types instead of silently coercing numbers.
        no_schema: true,
        strict_booleans: true,
    };
    let metadata: Metadata =
        serde_saphyr::from_str_with_options(&header, options).map_err(|error| {
            let mut location = Location::new(&relative_path, 2);
            if let Some(position) = error.location() {
                location.line = position.line() as usize + 1;
                location.column = position.column() as usize;
            }
            Finding::error("schema", error.to_string(), location)
        })?;
    for (field, value) in [
        ("id", metadata.id.as_str()),
        ("title", metadata.title.as_str()),
    ] {
        if value.trim().is_empty() || (field == "id" && value.chars().any(char::is_whitespace)) {
            let mut location = Location::new(&relative_path, *fields.get(field).unwrap_or(&2));
            location.field = Some(field.into());
            return Err(Finding::error(
                "schema",
                format!("{field} must be nonempty; IDs cannot contain whitespace"),
                location,
            )
            .into());
        }
    }
    let mut body_finding = None;
    let body = if mode == LoadMode::Full {
        let mut body = String::new();
        match reader.read_to_string(&mut body) {
            Ok(_) => Some(body),
            Err(error) => {
                body_finding = Some(Finding::error(
                    "read_file",
                    error.to_string(),
                    Location::new(&relative_path, line_number + 1),
                ));
                None
            }
        }
    } else {
        None
    };
    let markdown = body.as_deref().map(markdown::inspect).unwrap_or_default();
    let mut line_starts = vec![0];
    if let Some(body) = &body {
        line_starts.extend(
            body.bytes()
                .enumerate()
                .filter_map(|(offset, byte)| (byte == b'\n').then_some(offset + 1)),
        );
    }
    Ok(Document {
        metadata,
        path: path.into(),
        relative_path,
        body,
        body_finding,
        markdown,
        body_line: line_number + 1,
        fields,
        line_starts,
    })
}
