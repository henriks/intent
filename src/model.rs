use clap::ValueEnum;
use serde::{Deserialize, Serialize};

#[derive(Clone, Copy, Debug, Deserialize, Serialize, PartialEq, Eq, ValueEnum)]
#[serde(rename_all = "snake_case")]
pub enum EntityType {
    Concept,
    Capability,
    Requirement,
    Assumption,
    Decision,
}

#[derive(Clone, Copy, Debug, Deserialize, Serialize, PartialEq, Eq, PartialOrd, Ord, ValueEnum)]
#[serde(rename_all = "snake_case")]
#[value(rename_all = "snake_case")]
pub enum Relation {
    PartOf,
    Specifies,
    Refines,
    Assumes,
    Addresses,
    Reference,
}

impl Relation {
    pub const TYPED: [Self; 5] = [
        Self::PartOf,
        Self::Specifies,
        Self::Refines,
        Self::Assumes,
        Self::Addresses,
    ];

    pub fn field(self) -> &'static str {
        match self {
            Self::PartOf => "part_of",
            Self::Specifies => "specifies",
            Self::Refines => "refines",
            Self::Assumes => "assumes",
            Self::Addresses => "addresses",
            Self::Reference => "reference",
        }
    }

    pub fn endpoint_types(self) -> Option<(EntityType, EntityType)> {
        use EntityType::*;
        match self {
            Self::PartOf => Some((Capability, Capability)),
            Self::Specifies => Some((Requirement, Capability)),
            Self::Refines => Some((Requirement, Requirement)),
            Self::Assumes => Some((Requirement, Assumption)),
            Self::Addresses => Some((Decision, Requirement)),
            Self::Reference => None,
        }
    }
}

#[derive(Clone, Debug, Deserialize, Serialize, PartialEq, Eq)]
#[serde(deny_unknown_fields)]
pub struct Metadata {
    pub id: String,
    #[serde(rename = "type")]
    pub kind: EntityType,
    pub title: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub part_of: Vec<String>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub specifies: Vec<String>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub refines: Vec<String>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub assumes: Vec<String>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub addresses: Vec<String>,
}

impl Metadata {
    pub fn targets(&self, relation: Relation) -> &[String] {
        match relation {
            Relation::PartOf => &self.part_of,
            Relation::Specifies => &self.specifies,
            Relation::Refines => &self.refines,
            Relation::Assumes => &self.assumes,
            Relation::Addresses => &self.addresses,
            Relation::Reference => &[],
        }
    }
}

#[derive(Clone, Debug, Serialize, PartialEq, Eq)]
pub struct Location {
    pub path: String,
    pub line: usize,
    pub column: usize,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub field: Option<String>,
}

impl Location {
    pub fn new(path: &str, line: usize) -> Self {
        Self {
            path: path.into(),
            line,
            column: 1,
            field: None,
        }
    }
}

#[derive(Clone, Debug, Serialize)]
pub struct Finding {
    pub severity: &'static str,
    pub code: &'static str,
    pub message: String,
    pub location: Location,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub entity: Option<String>,
    #[serde(skip_serializing_if = "Vec::is_empty")]
    pub related: Vec<String>,
}

impl Finding {
    pub fn error(code: &'static str, message: impl Into<String>, location: Location) -> Self {
        Self {
            severity: "error",
            code,
            message: message.into(),
            location,
            entity: None,
            related: vec![],
        }
    }
}

#[derive(Clone, Copy, Debug, Serialize, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum Resolution {
    Resolved,
    Missing,
    Ambiguous,
    Invalid,
    File,
}

#[derive(Clone, Debug, Serialize)]
pub struct Edge {
    pub source: String,
    pub target: Option<String>,
    pub relation: Relation,
    pub resolution: Resolution,
    pub location: Location,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub target_path: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub fragment: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub destination: Option<String>,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, ValueEnum)]
#[serde(rename_all = "snake_case")]
pub enum Direction {
    Out,
    In,
    Both,
}
