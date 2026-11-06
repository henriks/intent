use crate::{
    contracts::{self, SchemaCheck},
    markdown::{self, SchemaFormat},
    mermaid::{self, DiagramCheck},
    model::{Direction, Edge, EntityType, Finding, Relation, Resolution},
    store::{self, Document, LoadMode},
};
use percent_encoding::percent_decode_str;
use serde_json::{Value, json};
use std::{
    collections::{BTreeMap, BTreeSet, HashMap, VecDeque},
    fs,
    path::{Path, PathBuf},
};

pub struct GraphEdge {
    pub edge: Edge,
    pub(crate) source: usize,
    pub(crate) target: Option<usize>,
}

pub struct EntryReference {
    pub edge: Edge,
    pub(crate) target: Option<usize>,
    file: Option<PathBuf>,
}

pub struct Repository {
    pub root: PathBuf,
    pub documents: Vec<Document>,
    pub entry_point: Option<store::EntryPoint>,
    pub entry_references: Vec<EntryReference>,
    pub edges: Vec<GraphEdge>,
    pub findings: Vec<Finding>,
    pub files_discovered: usize,
    pub mode: LoadMode,
    pub schema_checks: Vec<SchemaCheck>,
    pub diagram_checks: Vec<DiagramCheck>,
    schema_files: Vec<PathBuf>,
    linked_schema_files: BTreeSet<PathBuf>,
    contracts_checked: bool,
    diagrams_checked: bool,
    ids: HashMap<String, Vec<usize>>,
    paths: HashMap<PathBuf, usize>,
    outgoing: Vec<Vec<usize>>,
    incoming: Vec<Vec<usize>>,
    file_incoming: HashMap<PathBuf, Vec<usize>>,
}

impl Repository {
    pub fn load(root: PathBuf, mode: LoadMode) -> Self {
        let mut findings = vec![];
        let paths = store::scan(&root, mode, &mut findings);
        let files_discovered = paths.documents.len();
        let mut documents = vec![];
        for path in paths.documents {
            match store::read(&root, &path, mode) {
                Ok(document) => {
                    findings.extend(document.body_finding.clone());
                    documents.push(document);
                }
                Err(finding) => findings.push(*finding),
            }
        }
        let mut repository = Self {
            root,
            files_discovered,
            documents,
            entry_point: paths.entry_point,
            entry_references: vec![],
            findings,
            mode,
            schema_checks: vec![],
            diagram_checks: vec![],
            schema_files: paths.schemas,
            linked_schema_files: BTreeSet::new(),
            contracts_checked: false,
            diagrams_checked: false,
            edges: vec![],
            ids: HashMap::new(),
            paths: HashMap::new(),
            outgoing: vec![],
            incoming: vec![],
            file_incoming: HashMap::new(),
        };
        repository.index();
        repository
    }

    fn index(&mut self) {
        for (index, document) in self.documents.iter().enumerate() {
            self.ids
                .entry(document.metadata.id.clone())
                .or_default()
                .push(index);
            self.paths.insert(document.path.clone(), index);
        }
        self.outgoing = vec![vec![]; self.documents.len()];
        self.incoming = vec![vec![]; self.documents.len()];
        for indices in self.ids.values().filter(|indices| indices.len() > 1) {
            for &index in indices {
                let document = &self.documents[index];
                let mut finding = Finding::error(
                    "duplicate_id",
                    format!("ID {} is defined in multiple files", document.metadata.id),
                    document.location("id"),
                );
                finding.entity = Some(document.metadata.id.clone());
                finding.related = indices
                    .iter()
                    .map(|&index| self.documents[index].relative_path.clone())
                    .collect();
                self.findings.push(finding);
            }
        }
        for index in 0..self.documents.len() {
            let document = &self.documents[index];
            if document.metadata.kind == EntityType::Decision
                && document.metadata.addresses.is_empty()
            {
                let mut finding = Finding::error(
                    "missing_addresses",
                    "A Decision must address at least one Requirement",
                    document.location("addresses"),
                );
                finding.entity = Some(document.metadata.id.clone());
                self.findings.push(finding);
            }
            for relation in Relation::TYPED {
                let targets = self.documents[index].metadata.targets(relation).to_vec();
                let mut seen = BTreeSet::new();
                for target in targets {
                    let duplicate = !seen.insert(target.clone());
                    self.typed_edge(index, relation, target, duplicate);
                }
            }
        }
        if self.mode == LoadMode::Full {
            let mut external_anchors = BTreeMap::new();
            for source in 0..self.documents.len() {
                for &(offset, message) in &self.documents[source].markdown.issues {
                    let mut finding = Finding::error(
                        "link_syntax",
                        message,
                        self.documents[source].body_location(offset),
                    );
                    finding.entity = Some(self.documents[source].metadata.id.clone());
                    self.findings.push(finding);
                }
                let links: Vec<_> = self.documents[source]
                    .markdown
                    .links
                    .iter()
                    .map(|link| (link.destination.clone(), link.offset))
                    .collect();
                for (destination, offset) in links {
                    if !markdown::is_external(&destination) {
                        self.reference_edge(
                            Some(source),
                            destination,
                            offset,
                            &mut external_anchors,
                        );
                    }
                }
            }
            if let Some(entry) = &self.entry_point {
                for &(offset, message) in &entry.markdown.issues {
                    self.findings.push(Finding::error(
                        "link_syntax",
                        message,
                        entry.location(offset),
                    ));
                }
                let links: Vec<_> = entry
                    .markdown
                    .links
                    .iter()
                    .map(|link| (link.destination.clone(), link.offset))
                    .collect();
                for (destination, offset) in links {
                    if !markdown::is_external(&destination) {
                        self.reference_edge(None, destination, offset, &mut external_anchors);
                    }
                }
            }
        }
        for relation in [Relation::PartOf, Relation::Refines] {
            self.validate_cycles(relation);
        }
        self.sort_findings();
    }

    fn sort_findings(&mut self) {
        self.findings.sort_by(|a, b| {
            (
                &a.location.path,
                a.location.line,
                a.location.column,
                a.code,
                &a.message,
            )
                .cmp(&(
                    &b.location.path,
                    b.location.line,
                    b.location.column,
                    b.code,
                    &b.message,
                ))
        });
    }

    fn push_edge(
        &mut self,
        source: usize,
        target: Option<usize>,
        edge: Edge,
        file: Option<PathBuf>,
    ) {
        let index = self.edges.len();
        self.outgoing[source].push(index);
        if let Some(target) = target {
            self.incoming[target].push(index);
        }
        if let Some(file) = file {
            self.file_incoming.entry(file).or_default().push(index);
        }
        self.edges.push(GraphEdge {
            edge,
            source,
            target,
        });
    }

    fn typed_edge(
        &mut self,
        source: usize,
        relation: Relation,
        target_id: String,
        duplicate: bool,
    ) {
        let document = &self.documents[source];
        let source_id = document.metadata.id.clone();
        let location = document.location(relation.field());
        let mut edge = Edge {
            source: source_id.clone(),
            target: Some(target_id.clone()),
            relation,
            resolution: Resolution::Resolved,
            location: location.clone(),
            target_path: None,
            fragment: None,
            destination: None,
        };
        let target = match self.ids.get(&target_id).map(Vec::as_slice) {
            Some([index]) => Some(*index),
            Some(_) => {
                edge.resolution = Resolution::Ambiguous;
                None
            }
            None => {
                edge.resolution = Resolution::Missing;
                None
            }
        };
        if let Some(target) = target {
            edge.target_path = Some(self.documents[target].relative_path.clone());
        }
        let mut issues = vec![];
        match edge.resolution {
            Resolution::Missing => {
                issues.push(("unknown_target", format!("No entity has ID {target_id:?}")))
            }
            Resolution::Ambiguous => issues.push((
                "ambiguous_target",
                format!("Target ID {target_id:?} has multiple definitions"),
            )),
            _ => {}
        }
        if self.ids[&source_id].len() > 1 {
            edge.resolution = Resolution::Ambiguous;
        }
        if duplicate {
            issues.push((
                "duplicate_edge",
                format!("Duplicate {} target {target_id}", relation.field()),
            ));
            edge.resolution = Resolution::Invalid;
        }
        if source_id == target_id {
            issues.push((
                "self_relationship",
                format!("{} cannot refer to its own source", relation.field()),
            ));
            edge.resolution = Resolution::Invalid;
        }
        let (source_kind, target_kind) = relation.endpoint_types().unwrap();
        if document.metadata.kind != source_kind {
            issues.push((
                "source_type",
                format!("{} requires source type {source_kind:?}", relation.field()),
            ));
            edge.resolution = Resolution::Invalid;
        }
        if let Some(target) = target
            && self.documents[target].metadata.kind != target_kind
        {
            issues.push((
                "target_type",
                format!("{} requires target type {target_kind:?}", relation.field()),
            ));
            edge.resolution = Resolution::Invalid;
        }
        for (code, message) in issues {
            let mut finding = Finding::error(code, message, location.clone());
            finding.entity = Some(source_id.clone());
            finding.related.push(target_id.clone());
            self.findings.push(finding);
        }
        self.push_edge(source, target, edge, None);
    }

    fn reference_edge(
        &mut self,
        source: Option<usize>,
        destination: String,
        offset: usize,
        external_anchors: &mut BTreeMap<PathBuf, Result<BTreeSet<String>, String>>,
    ) {
        let (source_name, source_path, location) = if let Some(index) = source {
            let document = &self.documents[index];
            (
                document.metadata.id.clone(),
                document.path.clone(),
                document.body_location(offset),
            )
        } else {
            let entry = self.entry_point.as_ref().unwrap();
            (
                store::ENTRY_POINT.into(),
                entry.path.clone(),
                entry.location(offset),
            )
        };
        let (path_text, fragment) = destination
            .split_once('#')
            .map_or((destination.as_str(), None), |(path, fragment)| {
                (path, (!fragment.is_empty()).then_some(fragment))
            });
        let path_text = path_text.split('?').next().unwrap_or("");
        let mut edge = Edge {
            source: source_name,
            target: None,
            relation: Relation::Reference,
            resolution: Resolution::Resolved,
            location,
            target_path: None,
            fragment: None,
            destination: Some(destination.clone()),
        };
        let mut target = None;
        let mut file = None;
        let resolved = (|| -> Result<(), (&'static str, String)> {
            let decoded = percent_decode_str(path_text)
                .decode_utf8()
                .map_err(|e| ("link_encoding", e.to_string()))?;
            let path = if decoded.is_empty() {
                source_path.clone()
            } else {
                source_path.parent().unwrap().join(decoded.as_ref())
            };
            edge.target_path = Some(store::display_path(&self.root, &path));
            let canonical = path.canonicalize().map_err(|e| {
                (
                    "broken_link",
                    format!("Cannot resolve {destination:?}: {e}"),
                )
            })?;
            if !canonical.is_file() {
                return Err((
                    "invalid_reference_target",
                    format!("Local reference {destination:?} must target a regular file"),
                ));
            }
            file = Some(canonical.clone());
            edge.target_path = Some(store::display_path(&self.root, &canonical));
            // Physical contract discovery is independent of semantic ambiguity
            // and display paths. Preserve the native path for subsequent IO.
            if store::is_schema_file(&canonical) {
                self.linked_schema_files.insert(canonical.clone());
            }
            if let Some(fragment) = fragment {
                edge.fragment = Some(
                    percent_decode_str(fragment)
                        .decode_utf8()
                        .map_err(|e| ("link_encoding", e.to_string()))?
                        .into_owned(),
                );
            }
            if let Some(&index) = self.paths.get(&canonical) {
                let referenced = &self.documents[index];
                edge.target = Some(referenced.metadata.id.clone());
                if self.ids[&referenced.metadata.id].len() != 1 {
                    edge.resolution = Resolution::Ambiguous;
                    return Err((
                        "ambiguous_reference",
                        format!(
                            "Referenced entity {} has multiple definitions",
                            referenced.metadata.id
                        ),
                    ));
                }
                target = Some(index);
                if let Some(fragment) = &edge.fragment {
                    if referenced.body.is_none() {
                        return Err((
                            "read_reference",
                            "Referenced entity body is unavailable".into(),
                        ));
                    }
                    if !referenced.markdown.anchors.contains(fragment) {
                        return Err((
                            "broken_fragment",
                            format!("No heading {fragment:?} in {}", referenced.relative_path),
                        ));
                    }
                }
            } else {
                if canonical.starts_with(&self.root)
                    && canonical != self.root.join(store::ENTRY_POINT)
                    && canonical.extension().is_some_and(|ext| ext == "md")
                {
                    return Err((
                        "invalid_reference_target",
                        format!(
                            "{} is not a valid specification entity",
                            canonical.display()
                        ),
                    ));
                }
                edge.resolution = Resolution::File;
                if let Some(fragment) = &edge.fragment {
                    if !canonical.extension().is_some_and(|ext| ext == "md") {
                        return Err((
                            "unsupported_fragment",
                            "Section fragments are supported only for Markdown files".into(),
                        ));
                    }
                    let anchors = external_anchors
                        .entry(canonical.clone())
                        .or_insert_with(|| {
                            fs::read_to_string(&canonical)
                                .map(|body| markdown::inspect(&body).anchors)
                                .map_err(|e| e.to_string())
                        });
                    match anchors {
                        Ok(anchors) if anchors.contains(fragment) => {}
                        Ok(_) => {
                            return Err((
                                "broken_fragment",
                                format!("No heading {fragment:?} in {}", canonical.display()),
                            ));
                        }
                        Err(error) => return Err(("read_reference", error.clone())),
                    }
                }
            }
            if source.is_some_and(|index| self.ids[&self.documents[index].metadata.id].len() != 1) {
                edge.resolution = Resolution::Ambiguous;
            }
            Ok(())
        })();
        if let Err((code, message)) = resolved {
            if edge.resolution != Resolution::Ambiguous {
                edge.resolution = if code == "broken_link" {
                    Resolution::Missing
                } else {
                    Resolution::Invalid
                };
            }
            let mut finding = Finding::error(code, message, edge.location.clone());
            finding.entity = source.map(|_| edge.source.clone());
            self.findings.push(finding);
        }
        if let Some(source) = source {
            self.push_edge(source, target, edge, file);
        } else {
            self.entry_references
                .push(EntryReference { edge, target, file });
        }
    }

    fn validate_cycles(&mut self, relation: Relation) {
        // Iterative DFS: deep refinement chains must not consume the call stack.
        let mut adjacency = vec![vec![]; self.documents.len()];
        for edge in &self.edges {
            if edge.edge.relation == relation
                && edge.edge.resolution == Resolution::Resolved
                && let Some(target) = edge.target
            {
                adjacency[edge.source].push(target);
            }
        }
        let mut colors = vec![0u8; self.documents.len()];
        let mut positions = vec![0usize; self.documents.len()];
        for root in 0..self.documents.len() {
            if colors[root] != 0 {
                continue;
            }
            let mut path = vec![];
            let mut stack = vec![(root, false)];
            while let Some((node, exit)) = stack.pop() {
                if exit {
                    colors[node] = 2;
                    path.pop();
                } else if colors[node] == 1 {
                    let members: Vec<String> = path[positions[node]..]
                        .iter()
                        .map(|&index: &usize| self.documents[index].metadata.id.clone())
                        .collect();
                    let document = &self.documents[node];
                    let mut finding = Finding::error(
                        "cycle",
                        format!(
                            "{} cycle: {} -> {}",
                            relation.field(),
                            members.join(" -> "),
                            document.metadata.id
                        ),
                        document.location(relation.field()),
                    );
                    finding.entity = Some(document.metadata.id.clone());
                    finding.related = members;
                    self.findings.push(finding);
                } else if colors[node] == 0 {
                    colors[node] = 1;
                    positions[node] = path.len();
                    path.push(node);
                    stack.push((node, true));
                    for &child in adjacency[node].iter().rev() {
                        stack.push((child, false));
                    }
                }
            }
        }
    }

    pub fn resolve(&self, id: &str) -> Result<usize, String> {
        match self.ids.get(id).map(Vec::as_slice) {
            Some([index]) => Ok(*index),
            Some(indices) => Err(format!(
                "Ambiguous ID {id:?}: {}",
                indices
                    .iter()
                    .map(|&i| self.documents[i].relative_path.as_str())
                    .collect::<Vec<_>>()
                    .join(", ")
            )),
            None => Err(format!("Unknown entity ID {id:?}")),
        }
    }

    pub fn errors(&self) -> usize {
        self.findings
            .iter()
            .filter(|finding| finding.severity == "error")
            .count()
    }

    /// Contract checks belong to repository validation, not ordinary graph reads.
    pub fn validate_contracts(&mut self) {
        if self.contracts_checked || self.mode != LoadMode::Full {
            return;
        }
        self.contracts_checked = true;
        let mut files: BTreeSet<_> = self.schema_files.iter().cloned().collect();
        files.extend(self.linked_schema_files.iter().cloned());
        for path in files {
            let source = crate::model::Location::new(&store::display_path(&self.root, &path), 1);
            match fs::read_to_string(&path) {
                Ok(text) => {
                    let format = if path
                        .extension()
                        .is_some_and(|extension| extension == "json")
                    {
                        SchemaFormat::Json
                    } else {
                        SchemaFormat::Yaml
                    };
                    let (report, findings) = contracts::check(&text, format, source);
                    self.schema_checks.push(report);
                    self.findings.extend(findings);
                }
                Err(error) => {
                    self.schema_checks.push(SchemaCheck::new(source.clone()));
                    self.findings
                        .push(Finding::error("schema_read", error.to_string(), source));
                }
            }
        }
        for document in &self.documents {
            for block in &document.markdown.schemas {
                let source = document.body_location(block.offset);
                let (report, mut findings) = if block.closed {
                    contracts::check(&block.content, block.format, source)
                } else {
                    (
                        SchemaCheck::new(source.clone()),
                        vec![Finding::error(
                            "schema_fence",
                            "Unclosed schema fence",
                            source,
                        )],
                    )
                };
                for finding in &mut findings {
                    finding.entity = Some(document.metadata.id.clone());
                }
                self.schema_checks.push(report);
                self.findings.extend(findings);
            }
        }
        self.sort_findings();
    }

    pub fn coverage(&self) -> Value {
        let diagrams = self
            .documents
            .iter()
            .map(|document| document.markdown.diagrams.len())
            .sum::<usize>()
            + self
                .entry_point
                .as_ref()
                .map_or(0, |entry| entry.markdown.diagrams.len());
        let diagrams_scanned = self.mode == LoadMode::Full
            && self.documents.len() == self.files_discovered
            && self
                .documents
                .iter()
                .all(|document| document.body.is_some())
            && self
                .entry_point
                .as_ref()
                .is_some_and(|entry| entry.body.is_some())
            && !self
                .findings
                .iter()
                .any(|finding| matches!(finding.code, "read_directory" | "symlink"));
        json!({"files_discovered": self.files_discovered, "entities_loaded": self.documents.len(),
            "metadata_checked": true, "typed_relationships_checked": true,
            "markdown_references_checked": self.mode == LoadMode::Full,
            "entry_point_checked": self.mode == LoadMode::Full,
            "json_schemas_checked": self.contracts_checked,
            "schema_files_discovered": self.schema_files.len(),
            "schema_sources": self.schema_checks.len(),
            "schema_sources_checked": self.schema_checks.iter().filter(|source| source.checked).count(),
            "mermaid_checked": self.diagrams_checked && diagrams_scanned && self.diagram_checks.iter().all(|diagram| diagram.checked),
            "mermaid_scan_complete": diagrams_scanned,
            "mermaid_diagrams": diagrams,
            "mermaid_diagrams_checked": self.diagram_checks.iter().filter(|diagram| diagram.checked).count(),
            "schema_references_checked": false, "payloads_checked": false, "openapi_checked": false})
    }

    /// Mermaid checks run only as part of repository validation, without rendering.
    pub fn validate_mermaid(&mut self) {
        if self.diagrams_checked || self.mode != LoadMode::Full {
            return;
        }
        self.diagrams_checked = true;
        let mut validator = mermaid::Validator::default();
        for document in &self.documents {
            for block in &document.markdown.diagrams {
                let (report, mut findings) =
                    validator.check(block, |offset| document.body_location(offset));
                for finding in &mut findings {
                    finding.entity = Some(document.metadata.id.clone());
                }
                self.diagram_checks.push(report);
                self.findings.extend(findings);
            }
        }
        if let Some(entry) = &self.entry_point {
            for block in &entry.markdown.diagrams {
                let (report, findings) = validator.check(block, |offset| entry.location(offset));
                self.diagram_checks.push(report);
                self.findings.extend(findings);
            }
        }
        self.sort_findings();
    }

    fn indices(&self, node: usize, direction: Direction) -> Vec<usize> {
        let mut indices = BTreeSet::new();
        if direction != Direction::In {
            indices.extend(&self.outgoing[node]);
        }
        if direction != Direction::Out {
            indices.extend(&self.incoming[node]);
        }
        indices.into_iter().copied().collect()
    }

    fn neighbor(&self, edge: &GraphEdge, node: usize, direction: Direction) -> Option<usize> {
        if edge.edge.resolution != Resolution::Resolved {
            return None;
        }
        match direction {
            Direction::Out => edge.target,
            Direction::In => Some(edge.source),
            Direction::Both if edge.source == node => edge.target,
            Direction::Both => Some(edge.source),
        }
    }

    pub fn references(&self, node: usize, direction: Direction, relations: &[Relation]) -> Value {
        json!({"entity": self.documents[node].metadata.id,
            "edges": self.indices(node, direction).into_iter().filter_map(|index| {
                let edge = &self.edges[index].edge;
                (relations.is_empty() || relations.contains(&edge.relation)).then_some(edge)
            }).collect::<Vec<_>>()})
    }

    pub fn file_backlinks(&self, path: &Path) -> Result<Value, String> {
        let canonical = path
            .canonicalize()
            .map_err(|error| format!("Cannot resolve file {}: {error}", path.display()))?;
        if !canonical.is_file() {
            return Err(format!(
                "Reference target must be a file: {}",
                path.display()
            ));
        }
        let edges: Vec<_> = self
            .file_incoming
            .get(&canonical)
            .into_iter()
            .flatten()
            .map(|&index| &self.edges[index].edge)
            .collect();
        Ok(json!({"file": store::display_path(&self.root, &canonical), "edges": edges}))
    }

    /// Native targets of explicit Markdown links; presentation paths must never
    /// be reconstructed for filesystem access.
    pub(crate) fn referenced_files(&self) -> impl Iterator<Item = &PathBuf> {
        self.file_incoming.keys().chain(
            self.entry_references
                .iter()
                .filter_map(|reference| reference.file.as_ref()),
        )
    }

    pub fn traverse(
        &self,
        root: usize,
        direction: Direction,
        relations: &[Relation],
        depth: usize,
    ) -> Value {
        let mut distances = BTreeMap::from([(root, 0usize)]);
        let mut queue = VecDeque::from([root]);
        while let Some(node) = queue.pop_front() {
            let distance = distances[&node];
            if distance >= depth {
                continue;
            }
            for index in self.indices(node, direction) {
                let edge = &self.edges[index];
                if !relations.is_empty() && !relations.contains(&edge.edge.relation) {
                    continue;
                }
                if let Some(next) = self.neighbor(edge, node, direction)
                    && let std::collections::btree_map::Entry::Vacant(entry) = distances.entry(next)
                {
                    entry.insert(distance + 1);
                    queue.push_back(next);
                }
            }
        }
        let mut edges = BTreeSet::new();
        let mut boundary = BTreeSet::new();
        let mut frontier = BTreeSet::new();
        for &node in distances.keys() {
            for index in self.indices(node, direction) {
                let edge = &self.edges[index];
                if !relations.is_empty() && !relations.contains(&edge.edge.relation) {
                    continue;
                }
                if let Some(neighbor) = self.neighbor(edge, node, direction)
                    && !distances.contains_key(&neighbor)
                {
                    boundary.insert(index);
                    frontier.insert(self.documents[node].metadata.id.clone());
                    continue;
                }
                edges.insert(index);
            }
        }
        let mut entities: Vec<_> = distances
            .keys()
            .map(|&index| self.documents[index].projection(true))
            .collect();
        entities.sort_by(|a, b| a["id"].as_str().cmp(&b["id"].as_str()));
        json!({"root": self.documents[root].metadata.id, "entities": entities,
            "edges": edges.into_iter().map(|index| &self.edges[index].edge).collect::<Vec<_>>(),
            "boundary_edges": boundary.into_iter().map(|index| &self.edges[index].edge).collect::<Vec<_>>(),
            "frontier": frontier, "truncated": !frontier.is_empty()})
    }
}
