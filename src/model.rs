use clap::ValueEnum;
use serde::{Deserialize, Serialize};

#[derive(Clone, Copy, Debug, Deserialize, Serialize, PartialEq, Eq, ValueEnum)]
#[serde(rename_all = "snake_case")]
pub enum EntityType {
    Capability,
    Requirement,
    Assumption,
}

#[derive(Clone, Copy, Debug, Deserialize, Serialize, PartialEq, Eq, PartialOrd, Ord, ValueEnum)]
#[serde(rename_all = "snake_case")]
#[value(rename_all = "snake_case")]
pub enum Relation {
    PartOf,
    Specifies,
    Refines,
    Assumes,
    Reference,
}

impl Relation {
    pub const TYPED: [Self; 4] = [Self::PartOf, Self::Specifies, Self::Refines, Self::Assumes];

    pub fn field(self) -> &'static str {
        match self {
            Self::PartOf => "part_of",
            Self::Specifies => "specifies",
            Self::Refines => "refines",
            Self::Assumes => "assumes",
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
            Self::Reference => None,
        }
    }

    pub fn meaning(self) -> &'static str {
        match self {
            Self::PartOf => {
                "The source is a constituent activity of the target; containment does not import state or obligations"
            }
            Self::Specifies => {
                "The source states an obligation governing the target capability; the link does not prove satisfaction"
            }
            Self::Refines => {
                "The source makes part or all of the target obligation more precise, without asserting grouped sufficiency"
            }
            Self::Assumes => {
                "Fulfilling the source requirement relies on the target environmental condition being true"
            }
            Self::Reference => {
                "The source text refers to a file or section, without asserting a typed semantic relationship"
            }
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
}

impl Metadata {
    pub fn targets(&self, relation: Relation) -> &[String] {
        match relation {
            Relation::PartOf => &self.part_of,
            Relation::Specifies => &self.specifies,
            Relation::Refines => &self.refines,
            Relation::Assumes => &self.assumes,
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

pub fn ontology() -> serde_json::Value {
    use serde_json::json;
    json!({
        "entities": [
            {"type": "capability", "meaning": "A coherent activity with purpose, abstract state, and actions"},
            {"type": "requirement", "meaning": "An outcome, constraint, or policy the software must fulfill"},
            {"type": "assumption", "meaning": "A condition relied upon about the environment"}
        ],
        "required_fields": ["id", "type", "title"],
        "relationships": Relation::TYPED.iter().map(|relation| {
            let (source, target) = relation.endpoint_types().unwrap();
            json!({"name": relation, "meaning": relation.meaning(), "source_type": source, "target_type": target,
                "cardinality": "many", "acyclic": matches!(relation, Relation::PartOf | Relation::Refines)})
        }).collect::<Vec<_>>(),
        "reference": {"name": "reference", "source": "Markdown links", "typed_claim": false},
        "unknown_fields": "error",
        "identity": "Front matter id; independent of file name and title",
        "refinement": "Partial elaboration; does not assert grouped sufficiency or prove satisfaction",
        "validation": "Structural checks only; does not establish semantic consistency or completeness"
    })
}
