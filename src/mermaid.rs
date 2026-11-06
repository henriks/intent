//! Headless Mermaid parsing using the reader's bundled Pele parser.
use crate::{
    markdown::DiagramBlock,
    model::{Finding, Location},
};
use rquickjs::{CatchResultExt, Context, Function, Runtime};
use serde::{Deserialize, Serialize};
use std::time::{Duration, Instant};

pub const PARSER: &str = include_str!("../web/dist/mermaid-version.txt");
const BUNDLE: &str = include_str!("../web/dist/mermaid-check.js");

pub struct Parser {
    context: Context,
    runtime: Runtime,
}

#[derive(Debug, Deserialize)]
pub struct Outcome {
    pub checked: bool,
    pub valid: bool,
    pub diagram_type: Option<String>,
    pub code: Option<String>,
    pub message: Option<String>,
    #[serde(default)]
    pub line: usize,
    #[serde(default)]
    pub column: usize,
}

impl Parser {
    pub fn new() -> Result<Self, String> {
        let runtime = Runtime::new().map_err(|error| error.to_string())?;
        runtime.set_memory_limit(64 * 1024 * 1024);
        runtime.set_max_stack_size(1024 * 1024);
        let started = Instant::now();
        runtime.set_interrupt_handler(Some(Box::new(move || {
            started.elapsed() > Duration::from_secs(2)
        })));
        let context = Context::full(&runtime).map_err(|error| error.to_string())?;
        context.with(|ctx| {
            ctx.eval::<(), _>(BUNDLE)
                .catch(&ctx)
                .map_err(|error| error.to_string())
        })?;
        Ok(Self { context, runtime })
    }

    pub fn check(&self, source: &str) -> Result<Outcome, String> {
        let started = Instant::now();
        self.runtime.set_interrupt_handler(Some(Box::new(move || {
            started.elapsed() > Duration::from_secs(2)
        })));
        let result = self.context.with(|ctx| {
            ctx.globals()
                .get::<_, Function>("intentMermaidCheck")
                .and_then(|function| function.call::<_, String>((source,)))
                .catch(&ctx)
                .map_err(|error| error.to_string())
        })?;
        serde_json::from_str(&result).map_err(|error| error.to_string())
    }
}

#[derive(Debug, Serialize)]
pub struct DiagramCheck {
    pub source: Location,
    pub parser: &'static str,
    pub diagram_type: Option<String>,
    pub checked: bool,
    pub valid: bool,
}

#[derive(Default)]
pub struct Validator {
    parser: Option<Result<Parser, String>>,
}

impl Validator {
    pub fn check(
        &mut self,
        block: &DiagramBlock,
        locate: impl Fn(usize) -> Location,
    ) -> (DiagramCheck, Vec<Finding>) {
        let source = locate(block.offset);
        let mut report = DiagramCheck {
            source: source.clone(),
            parser: PARSER,
            diagram_type: None,
            checked: false,
            valid: false,
        };
        if !block.closed {
            return (
                report,
                vec![Finding::error(
                    "mermaid_fence",
                    "Unclosed Mermaid fence",
                    source,
                )],
            );
        }
        let outcome = self
            .parser
            .get_or_insert_with(Parser::new)
            .as_ref()
            .map_err(Clone::clone)
            .and_then(|parser| parser.check(&block.content));
        let outcome = match outcome {
            Ok(outcome) => outcome,
            Err(error) => {
                return (
                    report,
                    vec![Finding::error(
                        "mermaid_engine",
                        format!("{PARSER} could not check this diagram: {error}"),
                        source,
                    )],
                );
            }
        };
        report.diagram_type = outcome.diagram_type;
        report.checked = outcome.checked;
        report.valid = outcome.valid;
        if report.valid {
            return (report, vec![]);
        }
        let code = match outcome.code.as_deref() {
            Some("syntax") => "mermaid_syntax",
            Some("semantic") => "mermaid_semantic",
            Some("unsupported-diagram") => "mermaid_unsupported",
            Some("limit") => "mermaid_limit",
            _ => "mermaid_engine",
        };
        let location =
            locate(block.offset + error_offset(&block.content, outcome.line, outcome.column));
        let finding = Finding::error(
            code,
            format!(
                "{PARSER}: {}",
                outcome
                    .message
                    .unwrap_or_else(|| "Diagram could not be checked".into())
            ),
            location,
        );
        (report, vec![finding])
    }
}

// Pele positions use JavaScript's UTF-16 columns. Repository locations use UTF-8
// byte columns, so convert before applying front-matter/body offsets.
fn error_offset(source: &str, line: usize, column: usize) -> usize {
    if line == 0 {
        return 0;
    }
    let start: usize = source
        .split_inclusive('\n')
        .take(line - 1)
        .map(str::len)
        .sum();
    let text = source[start..].split('\n').next().unwrap_or("");
    let mut utf16 = 0;
    for (index, character) in text.char_indices() {
        if utf16 >= column.saturating_sub(1) {
            return start + index;
        }
        utf16 += character.len_utf16();
    }
    start + text.len()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn embedded_parser_accepts_a_sequence_and_locates_a_flowchart_syntax_error() {
        let parser = Parser::new().unwrap();
        let sequence = parser.check("sequenceDiagram\n A->>B: Hello\n").unwrap();
        assert!(sequence.valid);
        let invalid = parser.check("flowchart LR\n A[Start --> B[End]\n").unwrap();
        assert!(invalid.checked);
        assert!(!invalid.valid);
        assert_eq!(invalid.code.as_deref(), Some("syntax"));
        assert_eq!(invalid.line, 2);
        assert!(invalid.column > 0);
    }

    #[test]
    fn embedded_parser_handles_several_diagram_types_and_recovers_after_invalid_input() {
        let parser = Parser::new().unwrap();
        assert!(!parser.check("not-a-real-diagram").unwrap().checked);
        for source in [
            "flowchart LR\n A --> B\n",
            "stateDiagram-v2\n [*] --> Open\n Open --> Closed: close\n",
            "classDiagram\n class A\n A --> B\n",
            "erDiagram\n PERSON ||--o{ PROJECT : joins\n",
            "pie\n \"Accepted\" : 4\n \"Declined\" : 2\n",
            "gitGraph\n commit\n",
            "gantt\n dateFormat YYYY-MM-DD\n section Work\n Task: 2026-01-01, 1d\n",
        ] {
            let result = parser.check(source).unwrap();
            assert!(result.valid, "{source}: {result:?}");
        }
    }
}
