use crate::{
    graph::Repository,
    model::{EntityType, Relation, Resolution},
    store::{self, LoadMode},
};
use percent_encoding::{NON_ALPHANUMERIC, percent_decode_str, percent_encode};
use serde_json::{Value, json};
use std::{
    collections::{BTreeMap, BTreeSet, HashMap},
    fs, io,
    path::{Path, PathBuf},
};

pub struct Snapshot {
    pub repository: Repository,
    pub revision: u64,
    pub keys: Vec<String>,
    pub entities: HashMap<String, usize>,
    pub files: BTreeMap<String, PathBuf>,
    paths: HashMap<PathBuf, String>,
}

impl Snapshot {
    pub fn load(root: PathBuf, revision: u64) -> io::Result<Self> {
        fs::read_dir(&root)?;
        let repository = Repository::load(root.clone(), LoadMode::Full);
        let keys: Vec<_> = repository
            .documents
            .iter()
            .map(|document| key("entity", &document.path))
            .collect();
        let entities = keys
            .iter()
            .enumerate()
            .map(|(index, key)| (key.clone(), index))
            .collect();
        let mut paths: HashMap<_, _> = repository
            .documents
            .iter()
            .zip(&keys)
            .map(|(document, key)| (document.path.clone(), key.clone()))
            .collect();
        let mut candidates: BTreeSet<_> = repository.referenced_files().cloned().collect();
        let mut directories = vec![root];
        while let Some(directory) = directories.pop() {
            let Ok(entries) = fs::read_dir(directory) else {
                continue;
            };
            for entry in entries.flatten() {
                let Ok(kind) = entry.file_type() else {
                    continue;
                };
                if kind.is_dir() {
                    directories.push(entry.path());
                } else if kind.is_file() {
                    candidates.insert(entry.path());
                }
            }
        }
        let mut files = BTreeMap::new();
        for path in candidates {
            if paths.contains_key(&path) || !path.is_file() {
                continue;
            }
            let key = key("file", &path);
            paths.insert(path.clone(), key.clone());
            files.insert(key, path);
        }
        Ok(Self {
            repository,
            revision,
            keys,
            entities,
            files,
            paths,
        })
    }

    pub fn graph(&self) -> Value {
        let repository = &self.repository;
        let count = repository.documents.len();
        let mut parented = vec![false; count];
        let mut children = vec![vec![]; count];
        for edge in &repository.edges {
            if edge.edge.resolution == Resolution::Resolved
                && matches!(edge.edge.relation, Relation::PartOf | Relation::Refines)
                && let Some(parent) = edge.target
            {
                parented[edge.source] = true;
                children[parent].push(edge.source);
            }
        }
        let mut roots: Vec<_> = (0..count).filter(|&index| !parented[index]).collect();
        let mut seen = vec![false; count];
        let mut pending = roots.clone();
        while let Some(index) = pending.pop() {
            if std::mem::replace(&mut seen[index], true) {
                continue;
            }
            pending.extend(&children[index]);
        }
        roots.extend((0..count).filter(|&index| !seen[index]));
        roots.sort_by_key(|&index| {
            let document = &repository.documents[index];
            (
                &document.metadata.title,
                &document.metadata.id,
                &document.path,
            )
        });
        let entities: Vec<_> = repository
            .documents
            .iter()
            .enumerate()
            .map(|(index, document)| {
                let mut entity = document.projection(false);
                entity["key"] = self.keys[index].clone().into();
                entity["promoted"] = (!seen[index]).into();
                entity
            })
            .collect();
        let mut edges: Vec<_> = repository
            .edges
            .iter()
            .map(|edge| {
                let mut value = serde_json::to_value(&edge.edge).unwrap();
                value["source_key"] = self.keys[edge.source].clone().into();
                value["target_key"] = edge
                    .target
                    .filter(|_| edge.edge.resolution == Resolution::Resolved)
                    .map(|index| self.keys[index].as_str())
                    .into();
                if let Some(destination) = &edge.edge.destination
                    && let Ok(link) = self.link(&self.keys[edge.source], destination)
                {
                    value["file_key"] = link["key"].clone();
                }
                value
            })
            .collect();
        let entry_point = repository
            .entry_point
            .as_ref()
            .and_then(|entry| self.paths.get(&entry.path));
        if let Some(source_key) = entry_point {
            for reference in &repository.entry_references {
                let mut value = serde_json::to_value(&reference.edge).unwrap();
                value["source_key"] = source_key.clone().into();
                value["target_key"] = reference
                    .target
                    .filter(|_| reference.edge.resolution == Resolution::Resolved)
                    .map(|index| self.keys[index].as_str())
                    .into();
                if let Some(destination) = &reference.edge.destination
                    && let Ok(link) = self.link(source_key, destination)
                {
                    value["file_key"] = link["key"].clone();
                }
                edges.push(value);
            }
        }
        let sections: Vec<_> = [(EntityType::Concept, "Concepts"), (EntityType::Capability, "Capabilities"), (EntityType::Requirement, "Requirements"), (EntityType::Assumption, "Assumptions"), (EntityType::Decision, "Decisions")]
            .into_iter().map(|(kind, title)| json!({"type": kind, "title": title, "roots": roots.iter().filter(|&&index| repository.documents[index].metadata.kind == kind).map(|&index| &self.keys[index]).collect::<Vec<_>>()})).collect();
        let files: Vec<_> = self
            .files
            .iter()
            .map(|(key, path)| self.file_metadata(key, path))
            .collect();
        json!({"root": store::path_text(&repository.root), "revision": self.revision, "entry_point": entry_point,
            "entities": entities, "edges": edges, "sections": sections, "files": files,
            "findings": repository.findings, "complete": repository.errors() == 0,
            "coverage": repository.coverage()})
    }

    pub fn search(&self, text: &str) -> Vec<&str> {
        let terms: Vec<_> = text.split_whitespace().map(str::to_lowercase).collect();
        self.repository
            .documents
            .iter()
            .enumerate()
            .filter_map(|(index, document)| {
                let haystack = format!(
                    "{}\n{}\n{}\n{}",
                    document.metadata.id,
                    document.metadata.title,
                    document.relative_path,
                    document.body.as_deref().unwrap_or("")
                )
                .to_lowercase();
                terms
                    .iter()
                    .all(|term| haystack.contains(term))
                    .then_some(self.keys[index].as_str())
            })
            .collect()
    }

    pub fn document(&self, key: &str) -> Result<Value, String> {
        if let Some(&index) = self.entities.get(key) {
            let mut document = self.repository.documents[index].projection(true);
            document["key"] = key.into();
            document["kind"] = "entity".into();
            return Ok(document);
        }
        let path = self.files.get(key).ok_or("Unknown document")?;
        if let Some(entry) = &self.repository.entry_point
            && &entry.path == path
        {
            let mut document = self.file_metadata(key, path);
            document["body"] = entry.body.as_deref().into();
            return Ok(document);
        }
        if path.canonicalize().ok().as_ref() != Some(path) {
            return Err("The file target changed; refresh the specification".into());
        }
        let mut document = self.file_metadata(key, path);
        if language(path) == "image" {
            return Ok(document);
        }
        let metadata = fs::metadata(path).map_err(|error| error.to_string())?;
        if metadata.len() > 4 * 1024 * 1024 {
            return Err("This file is larger than the 4 MiB reader limit".into());
        }
        document["body"] = fs::read_to_string(path)
            .map_err(|error| format!("Cannot read file as text: {error}"))?
            .into();
        Ok(document)
    }

    fn file_metadata(&self, key: &str, path: &Path) -> Value {
        json!({"key": key, "kind": "file", "name": path.file_name().unwrap_or_default().to_string_lossy(),
            "path": store::display_path(&self.repository.root, path), "language": language(path), "schema": store::is_schema_file(path),
            "entry_point": self.repository.entry_point.as_ref().is_some_and(|entry| entry.path == path)})
    }

    pub fn link(&self, source: &str, destination: &str) -> Result<Value, String> {
        let source = self.source_path(source).ok_or("Unknown source document")?;
        if crate::markdown::is_external(destination) {
            return Err("External link".into());
        }
        let (path, fragment) = destination.split_once('#').unwrap_or((destination, ""));
        let path = path.split('?').next().unwrap_or("");
        let decoded = percent_decode_str(path)
            .decode_utf8()
            .map_err(|error| error.to_string())?;
        let target = if decoded.is_empty() {
            source.to_path_buf()
        } else {
            source.parent().unwrap().join(decoded.as_ref())
        };
        let canonical = target
            .canonicalize()
            .map_err(|error| format!("Cannot resolve link: {error}"))?;
        let key = self
            .paths
            .get(&canonical)
            .ok_or("File is not part of this specification or its explicit references")?;
        let fragment = percent_decode_str(fragment)
            .decode_utf8()
            .map_err(|error| error.to_string())?;
        Ok(json!({"key": key, "fragment": fragment}))
    }

    pub fn source_path(&self, key: &str) -> Option<&Path> {
        self.entities
            .get(key)
            .map(|&index| self.repository.documents[index].path.as_path())
            .or_else(|| self.files.get(key).map(PathBuf::as_path))
    }
}

fn key(prefix: &str, path: &Path) -> String {
    format!(
        "{prefix}:{}",
        percent_encode(path.as_os_str().as_encoded_bytes(), NON_ALPHANUMERIC)
    )
}

pub fn language(path: &Path) -> &'static str {
    match path
        .extension()
        .and_then(|extension| extension.to_str())
        .unwrap_or("")
        .to_ascii_lowercase()
        .as_str()
    {
        "json" => "json",
        "yaml" | "yml" => "yaml",
        "md" => "markdown",
        "rs" => "rust",
        "toml" => "ini",
        "proto" => "protobuf",
        "graphql" | "gql" => "graphql",
        "xml" => "xml",
        "js" => "javascript",
        "ts" => "typescript",
        "css" => "css",
        "svg" | "png" | "jpg" | "jpeg" | "gif" | "webp" => "image",
        _ => "plaintext",
    }
}
