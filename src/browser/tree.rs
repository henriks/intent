use crate::{
    graph::Repository,
    model::{EntityType, Relation, Resolution},
};
use std::{collections::BTreeSet, path::PathBuf};

pub const SECTIONS: [&str; 3] = ["Capabilities", "Requirements", "Assumptions"];

#[derive(Clone, Debug, PartialEq, Eq, PartialOrd, Ord)]
pub enum Step {
    Section(usize),
    Entity {
        path: PathBuf,
        via: Option<(Relation, bool, usize, usize)>,
    },
}
pub type Key = Vec<Step>;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Target {
    Section(usize),
    Entity(usize),
    Terminal(usize),
}

#[derive(Clone, Debug)]
pub struct Row {
    pub key: Key,
    pub target: Target,
    pub via: Option<(usize, bool)>,
    pub parent: Option<usize>,
    pub depth: usize,
    pub backreference: bool,
    pub expandable: bool,
}

#[derive(Clone, Copy)]
struct Branch {
    edge: usize,
    incoming: bool,
    entity: Option<usize>,
}

pub struct Tree {
    pub roots: [Vec<usize>; 3],
    branches: Vec<Vec<Branch>>,
}

impl Tree {
    pub fn new(repository: &Repository) -> Self {
        let count = repository.documents.len();
        let mut tree = Self {
            roots: Default::default(),
            branches: vec![vec![]; count],
        };
        let mut parented = vec![false; count];
        let mut children = vec![vec![]; count];
        for (index, graph_edge) in repository.edges.iter().enumerate() {
            let resolved = graph_edge.edge.resolution == Resolution::Resolved;
            let target = graph_edge.target.filter(|_| resolved);
            tree.branches[graph_edge.source].push(Branch {
                edge: index,
                incoming: false,
                entity: target,
            });
            if let Some(endpoint) = graph_edge.target {
                tree.branches[endpoint].push(Branch {
                    edge: index,
                    incoming: true,
                    entity: resolved.then_some(graph_edge.source),
                });
            }
            if matches!(
                graph_edge.edge.relation,
                Relation::PartOf | Relation::Refines
            ) && let Some(parent) = target
            {
                parented[graph_edge.source] = true;
                children[parent].push(graph_edge.source);
            }
        }
        for (index, document) in repository.documents.iter().enumerate() {
            if !parented[index] {
                tree.roots[section(document.metadata.kind)].push(index);
            }
        }
        // Invalid/cyclic repositories remain readable: promote every entity
        // unreachable through the hierarchy rather than silently hiding it.
        let mut seen = vec![false; count];
        let mut stack: Vec<_> = tree.roots.iter().flatten().copied().collect();
        while let Some(index) = stack.pop() {
            if std::mem::replace(&mut seen[index], true) {
                continue;
            }
            stack.extend(&children[index]);
        }
        for (index, document) in repository.documents.iter().enumerate() {
            if !seen[index] {
                tree.roots[section(document.metadata.kind)].push(index);
            }
        }
        let order = |index: usize| {
            let document = &repository.documents[index];
            (
                &document.metadata.title,
                &document.metadata.id,
                &document.path,
            )
        };
        for roots in &mut tree.roots {
            roots.sort_by(|&a, &b| order(a).cmp(&order(b)));
        }
        for branches in &mut tree.branches {
            branches.sort_by_key(|branch| {
                let edge = &repository.edges[branch.edge].edge;
                let hierarchy_child = branch.incoming
                    && matches!(edge.relation, Relation::PartOf | Relation::Refines);
                (
                    !hierarchy_child,
                    edge.relation,
                    !branch.incoming,
                    branch.entity.map(order),
                    branch.edge,
                )
            });
        }
        tree
    }

    pub fn section_key(section: usize) -> Key {
        vec![Step::Section(section)]
    }

    pub fn rows(&self, repository: &Repository, expanded: &BTreeSet<Key>) -> Vec<Row> {
        let mut rows = vec![];
        let mut stack: Vec<_> = (0..3)
            .rev()
            .map(|index| Row {
                key: Self::section_key(index),
                target: Target::Section(index),
                via: None,
                parent: None,
                depth: 0,
                backreference: false,
                expandable: !self.roots[index].is_empty(),
            })
            .collect();
        while let Some(row) = stack.pop() {
            let parent = rows.len();
            if row.expandable && expanded.contains(&row.key) {
                match row.target {
                    Target::Section(index) => {
                        for &entity in self.roots[index].iter().rev() {
                            let mut key = row.key.clone();
                            key.push(Step::Entity {
                                path: repository.documents[entity].path.clone(),
                                via: None,
                            });
                            stack.push(Row {
                                key,
                                target: Target::Entity(entity),
                                via: None,
                                parent: Some(parent),
                                depth: row.depth + 1,
                                backreference: false,
                                expandable: !self.branches[entity].is_empty(),
                            });
                        }
                    }
                    Target::Entity(entity) => {
                        for branch in self.branches[entity].iter().rev() {
                            let edge = &repository.edges[branch.edge];
                            let document = branch.entity.unwrap_or(edge.source);
                            let path = &repository.documents[document].path;
                            let backreference = branch.entity.is_some() && row.key.iter().any(|step| {
                                matches!(step, Step::Entity { path: ancestor, .. } if ancestor == path)
                            });
                            let mut key = row.key.clone();
                            key.push(Step::Entity {
                                path: path.clone(),
                                via: Some((
                                    edge.edge.relation,
                                    branch.incoming,
                                    edge.edge.location.line,
                                    edge.edge.location.column,
                                )),
                            });
                            stack.push(Row {
                                key,
                                target: branch
                                    .entity
                                    .map_or(Target::Terminal(branch.edge), Target::Entity),
                                via: Some((branch.edge, branch.incoming)),
                                parent: Some(parent),
                                depth: row.depth + 1,
                                backreference,
                                expandable: branch.entity.is_some_and(|index| {
                                    !backreference && !self.branches[index].is_empty()
                                }),
                            });
                        }
                    }
                    Target::Terminal(_) => {}
                }
            }
            rows.push(row);
        }
        rows
    }
}

fn section(kind: EntityType) -> usize {
    match kind {
        EntityType::Capability => 0,
        EntityType::Requirement => 1,
        EntityType::Assumption => 2,
    }
}
