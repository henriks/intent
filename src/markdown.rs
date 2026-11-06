use std::collections::BTreeSet;

#[derive(Debug)]
pub struct Link {
    pub destination: String,
    pub offset: usize,
}

#[derive(Debug, Default)]
pub struct Markdown {
    pub links: Vec<Link>,
    pub anchors: BTreeSet<String>,
    pub issues: Vec<(usize, &'static str)>,
    pub schemas: Vec<SchemaBlock>,
    pub diagrams: Vec<DiagramBlock>,
}

#[derive(Clone, Copy, Debug)]
pub enum SchemaFormat {
    Json,
    Yaml,
}

#[derive(Debug)]
pub struct SchemaBlock {
    pub format: SchemaFormat,
    pub content: String,
    pub offset: usize,
    pub closed: bool,
}

#[derive(Debug)]
pub struct DiagramBlock {
    pub content: String,
    pub offset: usize,
    pub closed: bool,
}

struct Fence {
    marker: u8,
    count: usize,
    schema: Option<SchemaBlock>,
    diagram: Option<DiagramBlock>,
}

/// Scan only our file-reference syntax, headings, and labelled code blocks.
/// This deliberately does not parse or render general Markdown.
pub fn inspect(body: &str) -> Markdown {
    let mut result = Markdown::default();
    let mut fence: Option<Fence> = None;
    let mut offset = 0;
    for line in body.split_inclusive('\n') {
        let trimmed = line.trim_start_matches(' ');
        let indent = line.len() - trimmed.len();
        let marker = trimmed.as_bytes().first().copied().unwrap_or_default();
        let marker_len = trimmed.bytes().take_while(|&byte| byte == marker).count();
        if let Some(opening) = &mut fence {
            if indent < 4
                && marker == opening.marker
                && marker_len >= opening.count
                && trimmed[marker_len..].trim().is_empty()
            {
                let opening = fence.take().unwrap();
                if let Some(mut schema) = opening.schema {
                    schema.closed = true;
                    result.schemas.push(schema);
                }
                if let Some(mut diagram) = opening.diagram {
                    diagram.closed = true;
                    result.diagrams.push(diagram);
                }
            } else if let Some(schema) = &mut opening.schema {
                schema.content.push_str(line);
            } else if let Some(diagram) = &mut opening.diagram {
                diagram.content.push_str(line);
            }
            offset += line.len();
            continue;
        }
        if indent >= 4 || trimmed.starts_with('\t') {
            offset += line.len();
            continue;
        }
        if matches!(marker, b'`' | b'~') && marker_len >= 3 {
            let format = match trimmed[marker_len..].trim() {
                "json-schema" => Some(SchemaFormat::Json),
                "yaml-schema" => Some(SchemaFormat::Yaml),
                _ => None,
            };
            fence = Some(Fence {
                marker,
                count: marker_len,
                schema: format.map(|format| SchemaBlock {
                    format,
                    content: String::new(),
                    offset: offset + line.len(),
                    closed: false,
                }),
                diagram: (trimmed[marker_len..].split_whitespace().next() == Some("mermaid")).then(
                    || DiagramBlock {
                        content: String::new(),
                        offset: offset + line.len(),
                        closed: false,
                    },
                ),
            });
            offset += line.len();
            continue;
        }
        let hashes = trimmed.bytes().take_while(|&byte| byte == b'#').count();
        if (1..=6).contains(&hashes)
            && trimmed
                .as_bytes()
                .get(hashes)
                .is_none_or(u8::is_ascii_whitespace)
        {
            let title = trimmed[hashes..].trim();
            let without_hashes = title.trim_end_matches('#');
            let title = if without_hashes.ends_with(char::is_whitespace) {
                without_hashes.trim_end()
            } else {
                title
            };
            let base = slug(title);
            let mut anchor = base.clone();
            let mut suffix = 1;
            while result.anchors.contains(&anchor) {
                anchor = format!("{base}-{suffix}");
                suffix += 1;
            }
            result.anchors.insert(anchor);
        }
        scan_links(line, offset, &mut result);
        offset += line.len();
    }
    if let Some(opening) = fence {
        if let Some(schema) = opening.schema {
            result.schemas.push(schema);
        }
        if let Some(diagram) = opening.diagram {
            result.diagrams.push(diagram);
        }
    }
    result
}

fn next_unescaped(bytes: &[u8], mut start: usize, wanted: u8) -> Option<usize> {
    while start < bytes.len() {
        if bytes[start] == b'\\' {
            start += 2;
        } else if bytes[start] == wanted {
            return Some(start);
        } else {
            start += 1;
        }
    }
    None
}

fn scan_links(line: &str, base: usize, result: &mut Markdown) {
    let bytes = line.as_bytes();
    let mut cursor = 0;
    while cursor < bytes.len() {
        if bytes[cursor] == b'\\' {
            cursor += 2;
            continue;
        }
        if bytes[cursor] == b'`' {
            let count = bytes[cursor..]
                .iter()
                .take_while(|&&byte| byte == b'`')
                .count();
            let mut end = cursor + count;
            let mut closed = None;
            while let Some(next) = bytes[end..]
                .iter()
                .position(|&byte| byte == b'`')
                .map(|position| end + position)
            {
                let closing = bytes[next..]
                    .iter()
                    .take_while(|&&byte| byte == b'`')
                    .count();
                if closing == count {
                    closed = Some(next + closing);
                    break;
                }
                end = next + closing;
            }
            cursor = closed.unwrap_or(cursor + count);
            continue;
        }
        if bytes[cursor] != b'[' {
            cursor += 1;
            continue;
        }
        let Some(close) = next_unescaped(bytes, cursor + 1, b']') else {
            break;
        };
        if bytes.get(close + 1) == Some(&b':') || bytes.get(close + 1) == Some(&b'[') {
            result.issues.push((
                base + cursor,
                "Reference-style links are not supported; use [label](path)",
            ));
            cursor = close + 2;
            continue;
        }
        if bytes.get(close + 1) != Some(&b'(') {
            cursor = close + 1;
            continue;
        }
        let Some(end) = next_unescaped(bytes, close + 2, b')') else {
            result
                .issues
                .push((base + cursor, "Unterminated inline link"));
            break;
        };
        let image = cursor > 0
            && bytes[cursor - 1] == b'!'
            && bytes[..cursor - 1]
                .iter()
                .rev()
                .take_while(|&&byte| byte == b'\\')
                .count()
                % 2
                == 0;
        if !image {
            let destination = &line[close + 2..end];
            if bytes[cursor + 1..close].contains(&b'[')
                || destination.chars().any(char::is_whitespace)
                || destination.contains(['(', '\\', '<', '>'])
            {
                result.issues.push((base + cursor, "Use single-line [label](path) links without nested labels, titles, or escapes; percent-encode special path characters"));
            } else {
                result.links.push(Link {
                    destination: destination.into(),
                    offset: base + cursor,
                });
            }
        }
        cursor = end + 1;
    }
}

fn slug(title: &str) -> String {
    title
        .to_lowercase()
        .chars()
        .filter_map(|c| {
            if c.is_alphanumeric() || c == '_' || c == '-' {
                Some(c)
            } else if c.is_whitespace() {
                Some('-')
            } else {
                None
            }
        })
        .collect()
}

pub fn is_external(destination: &str) -> bool {
    if destination.starts_with("//") {
        return true;
    }
    destination.split_once(':').is_some_and(|(scheme, _)| {
        !scheme.is_empty()
            && scheme.as_bytes()[0].is_ascii_alphabetic()
            && scheme
                .bytes()
                .all(|c| c.is_ascii_alphanumeric() || matches!(c, b'+' | b'-' | b'.'))
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn scans_file_references_and_headings_while_skipping_code_and_images() {
        let parsed = inspect(
            "# Hello World!\n# Hello World!\n## Accept\n[go](other.md#accept)\n`[code](missing.md)`\n```md\n[fenced](missing.md)\n```\n![image](asset.png)\n",
        );
        assert_eq!(parsed.links.len(), 1);
        assert_eq!(parsed.links[0].destination, "other.md#accept");
        assert_eq!(
            parsed.anchors,
            ["accept", "hello-world", "hello-world-1"]
                .into_iter()
                .map(String::from)
                .collect()
        );
        assert!(parsed.issues.is_empty());
        assert!(inspect("`[code](missing.md)`").links.is_empty());
    }

    #[test]
    fn reports_link_forms_outside_the_supported_subset() {
        let parsed = inspect(
            "[reference][target]\n[target]: file.md\n[nested](file(name).md)\n[title](file.md \"Title\")\n",
        );
        assert!(parsed.links.is_empty());
        assert_eq!(parsed.issues.len(), 4);
    }
}
