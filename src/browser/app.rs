// Navigation and Markdown preview adapted from ticket-browser (MIT).
// See third-party/ticket-browser-LICENSE.
use super::tree::{Key, Row, SECTIONS, Step, Target, Tree};
use crate::{graph::Repository, model::Relation, store::LoadMode};
use crossterm::event::{KeyCode, KeyEvent, KeyModifiers};
use ratatui::{
    Frame,
    layout::{Constraint, Layout},
    style::{Color, Modifier, Style},
    text::{Line, Text},
    widgets::{
        Block, BorderType, Borders, List, ListItem, ListState, Paragraph, Scrollbar,
        ScrollbarOrientation, ScrollbarState, Wrap,
    },
};
use std::collections::BTreeSet;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Focus {
    Tree,
    Preview,
}

struct Preview {
    target: Option<Target>,
    diagnostics: bool,
    width: u16,
    paragraph: Paragraph<'static>,
    lines: usize,
}

pub struct App {
    pub repository: Repository,
    tree: Tree,
    pub rows: Vec<Row>,
    pub expanded: BTreeSet<Key>,
    pub state: ListState,
    pub focus: Focus,
    pub scroll: usize,
    pub preview_height: usize,
    pub max_scroll: usize,
    pub error: Option<String>,
    light: bool,
    diagnostics: bool,
    preview: Option<Preview>,
}

impl App {
    pub fn new(repository: Repository, light: bool) -> Self {
        let tree = Tree::new(&repository);
        let mut app = Self {
            repository,
            tree,
            rows: vec![],
            expanded: (0..3).map(Tree::section_key).collect(),
            state: ListState::default(),
            focus: Focus::Tree,
            scroll: 0,
            preview_height: 0,
            max_scroll: 0,
            error: None,
            light,
            diagnostics: false,
            preview: None,
        };
        app.rebuild(None);
        if let Some(index) = app
            .rows
            .iter()
            .position(|row| matches!(row.target, Target::Entity(_)))
        {
            app.state.select(Some(index));
        }
        app
    }

    pub fn selected(&self) -> Option<&Row> {
        self.state.selected().and_then(|index| self.rows.get(index))
    }

    fn rebuild(&mut self, preferred: Option<Key>) {
        self.rows = self.tree.rows(&self.repository, &self.expanded);
        let index = preferred
            .and_then(|key| self.rows.iter().position(|row| row.key == key))
            .unwrap_or(self.state.selected().unwrap_or(0))
            .min(self.rows.len().saturating_sub(1));
        self.state.select((!self.rows.is_empty()).then_some(index));
    }

    pub fn reload(&mut self) {
        // Preserve the usable snapshot if the root itself has become unreadable.
        if let Err(error) = std::fs::read_dir(&self.repository.root) {
            self.error = Some(format!("Reload failed: {error}"));
            return;
        }
        let selected = self.selected().map(|row| row.key.clone());
        let repository = Repository::load(self.repository.root.clone(), LoadMode::Full);
        let paths: BTreeSet<_> = repository
            .documents
            .iter()
            .map(|document| &document.path)
            .collect();
        self.expanded.retain(|key| {
            key.iter().all(|step| match step {
                Step::Section(_) => true,
                Step::Entity { path, .. } => paths.contains(path),
            })
        });
        self.tree = Tree::new(&repository);
        self.repository = repository;
        self.error = None;
        self.preview = None;
        self.scroll = 0;
        self.rebuild(selected);
    }

    pub fn key(&mut self, key: KeyEvent) -> bool {
        let before = self.selected().map(|row| row.key.clone());
        match key.code {
            KeyCode::Char('q') => return true,
            KeyCode::Char('c') if key.modifiers.contains(KeyModifiers::CONTROL) => return true,
            KeyCode::Tab | KeyCode::BackTab => {
                self.focus = if self.focus == Focus::Tree {
                    Focus::Preview
                } else {
                    Focus::Tree
                }
            }
            KeyCode::Char('r') => self.reload(),
            KeyCode::Char('!') => {
                self.diagnostics = !self.diagnostics;
                self.focus = Focus::Preview;
                self.scroll = 0;
                self.preview = None;
            }
            code if self.focus == Focus::Tree => {
                let index = self.state.selected().unwrap_or(0);
                match code {
                    KeyCode::Up | KeyCode::Char('k') => {
                        self.state.select(Some(index.saturating_sub(1)))
                    }
                    KeyCode::Down | KeyCode::Char('j') => self
                        .state
                        .select(Some((index + 1).min(self.rows.len().saturating_sub(1)))),
                    KeyCode::Home | KeyCode::Char('g') => self.state.select(Some(0)),
                    KeyCode::End | KeyCode::Char('G') => {
                        self.state.select(Some(self.rows.len().saturating_sub(1)))
                    }
                    KeyCode::Right | KeyCode::Char('l' | ' ') | KeyCode::Enter => {
                        if let Some(row) = self.selected().filter(|row| row.expandable) {
                            self.expanded.insert(row.key.clone());
                        }
                        self.rebuild(before.clone());
                    }
                    KeyCode::Left | KeyCode::Char('h') => {
                        if let Some(row) = self.selected() {
                            let key = row.key.clone();
                            let parent = row.parent;
                            if !self.expanded.remove(&key)
                                && let Some(parent) = parent
                            {
                                self.state.select(Some(parent));
                            }
                        }
                        self.rebuild(self.selected().map(|row| row.key.clone()));
                    }
                    _ => {}
                }
            }
            code => {
                let half = (self.preview_height / 2).max(1);
                match code {
                    KeyCode::Up | KeyCode::Char('k') => self.scroll = self.scroll.saturating_sub(1),
                    KeyCode::Down | KeyCode::Char('j') => {
                        self.scroll = self.scroll.saturating_add(1)
                    }
                    KeyCode::PageUp | KeyCode::Char('b' | 'u') => {
                        self.scroll = self.scroll.saturating_sub(half)
                    }
                    KeyCode::PageDown | KeyCode::Char('f' | 'd') => {
                        self.scroll = self.scroll.saturating_add(half)
                    }
                    KeyCode::Home | KeyCode::Char('g') => self.scroll = 0,
                    KeyCode::End | KeyCode::Char('G') => self.scroll = self.max_scroll,
                    _ => {}
                }
                self.scroll = self.scroll.min(self.max_scroll);
            }
        }
        if before != self.selected().map(|row| row.key.clone()) {
            self.scroll = 0;
            self.preview = None;
            self.diagnostics = false;
        }
        false
    }

    fn row_label(&self, row: &Row) -> String {
        let content = match row.target {
            Target::Section(index) => {
                format!("{} ({})", SECTIONS[index], self.tree.roots[index].len())
            }
            Target::Entity(index) => {
                let document = &self.repository.documents[index];
                format!(
                    "[{}] {} ({})",
                    match document.metadata.kind {
                        crate::model::EntityType::Capability => "C",
                        crate::model::EntityType::Requirement => "R",
                        crate::model::EntityType::Assumption => "A",
                    },
                    single_line(&document.metadata.title),
                    single_line(&document.metadata.id)
                )
            }
            Target::Terminal(index) => {
                let edge = &self.repository.edges[index].edge;
                let incoming = row.via.is_some_and(|(_, incoming)| incoming);
                let target = if incoming {
                    edge.source.as_str()
                } else {
                    edge.target
                        .as_deref()
                        .or(edge.target_path.as_deref())
                        .or(edge.destination.as_deref())
                        .unwrap_or("unknown target")
                };
                format!("{} [{:?}]", single_line(target), edge.resolution)
            }
        };
        let relation = row
            .via
            .map(|(index, incoming)| {
                format!(
                    "{} {} · ",
                    if incoming { "←" } else { "→" },
                    self.repository.edges[index].edge.relation.field()
                )
            })
            .unwrap_or_default();
        let marker = if row.backreference {
            "↩"
        } else if !row.expandable {
            "•"
        } else if self.expanded.contains(&row.key) {
            "▾"
        } else {
            "▸"
        };
        format!(
            "{}{} {relation}{content}",
            "  ".repeat(row.depth.min(100)),
            marker
        )
    }

    pub fn draw(&mut self, frame: &mut Frame) {
        let area = frame.area();
        let base = self.base_style();
        frame.render_widget(Block::default().style(base), area);
        if area.width < 60 || area.height < 12 {
            frame.render_widget(
                Paragraph::new("Window too small (minimum 60×12); q quits"),
                area,
            );
            return;
        }
        let vertical = Layout::vertical([Constraint::Min(0), Constraint::Length(1)]).split(area);
        let panes = Layout::horizontal([Constraint::Percentage(45), Constraint::Percentage(55)])
            .split(vertical[0]);
        let border = |title: &str, focus: Focus| {
            Block::default()
                .borders(Borders::ALL)
                .border_type(BorderType::Rounded)
                .title(title.to_owned())
                .border_style(Style::default().fg(if self.focus == focus {
                    Color::Blue
                } else {
                    Color::DarkGray
                }))
        };
        let items: Vec<_> = self
            .rows
            .iter()
            .map(|row| {
                ListItem::new(self.row_label(row)).style(
                    if matches!(row.target, Target::Section(_)) {
                        base.add_modifier(Modifier::BOLD)
                    } else if row.backreference {
                        base.fg(Color::DarkGray)
                    } else {
                        base
                    },
                )
            })
            .collect();
        frame.render_stateful_widget(
            List::new(items)
                .block(border("Specification graph", Focus::Tree))
                .highlight_style(Style::default().bg(Color::Blue).fg(Color::White)),
            panes[0],
            &mut self.state,
        );

        let preview_block = border(
            if self.diagnostics {
                "Findings"
            } else {
                "Markdown preview"
            },
            Focus::Preview,
        );
        let scrollbar_area = preview_block.inner(panes[1]);
        let mut inner = scrollbar_area;
        inner.width = inner.width.saturating_sub(1);
        self.preview_height = usize::from(inner.height);
        let target = self.selected().map(|row| row.target);
        if self.preview.as_ref().is_none_or(|preview| {
            preview.target != target
                || preview.width != inner.width
                || preview.diagnostics != self.diagnostics
        }) {
            let markdown = if self.diagnostics {
                self.findings_markdown()
            } else {
                self.preview_markdown(target)
            };
            let options = tui_markdown::Options::new(MarkdownStyle(self.light))
                .table_width(inner.width)
                .code_theme(if self.light {
                    tui_markdown::BuiltinCodeTheme::InspiredGitHub
                } else {
                    tui_markdown::BuiltinCodeTheme::Base16OceanDark
                });
            let rendered = tui_markdown::from_str_with_options(&markdown, &options);
            let text = Text::from(
                rendered
                    .lines
                    .into_iter()
                    .map(|line| {
                        Line::from(
                            line.spans
                                .into_iter()
                                .map(|span| {
                                    ratatui::text::Span::styled(
                                        span.content.into_owned(),
                                        span.style,
                                    )
                                })
                                .collect::<Vec<_>>(),
                        )
                        .style(line.style)
                    })
                    .collect::<Vec<_>>(),
            );
            let paragraph = Paragraph::new(text).style(base).wrap(Wrap { trim: false });
            let lines = paragraph.line_count(inner.width);
            self.preview = Some(Preview {
                target,
                diagnostics: self.diagnostics,
                width: inner.width,
                paragraph,
                lines,
            });
        }
        let preview = self.preview.as_ref().unwrap();
        self.max_scroll = preview
            .lines
            .saturating_sub(self.preview_height)
            .min(u16::MAX as usize);
        self.scroll = self.scroll.min(self.max_scroll);
        frame.render_widget(preview_block, panes[1]);
        frame.render_widget(
            preview.paragraph.clone().scroll((self.scroll as u16, 0)),
            inner,
        );
        if self.max_scroll > 0 {
            frame.render_stateful_widget(
                Scrollbar::new(ScrollbarOrientation::VerticalRight),
                scrollbar_area,
                &mut ScrollbarState::new(preview.lines)
                    .position(self.scroll)
                    .viewport_content_length(self.preview_height),
            );
        }
        let footer = if let Some(error) = &self.error {
            single_line(error)
        } else {
            format!(
                "{}tab pane · j/k move · h/l fold · u/d page · ! findings ({}) · r reload · q quit",
                if self.repository.errors() > 0 {
                    "Partial · "
                } else {
                    ""
                },
                self.repository.findings.len()
            )
        };
        frame.render_widget(
            Paragraph::new(footer).style(if self.error.is_some() || self.repository.errors() > 0 {
                base.fg(Color::Red)
            } else {
                base
            }),
            vertical[1],
        );
    }

    pub fn preview_markdown(&self, target: Option<Target>) -> String {
        let Some(target) = target else {
            return "No entity selected".into();
        };
        match target {
            Target::Entity(index) => {
                let document = &self.repository.documents[index];
                let mut text = format!(
                    "# {}\n\n- ID: `{}`\n- Type: {}\n- Path: `{}`\n",
                    single_line(&document.metadata.title),
                    single_line(&document.metadata.id),
                    kind(document.metadata.kind),
                    single_line(&document.relative_path)
                );
                for relation in Relation::TYPED {
                    let targets = document.metadata.targets(relation);
                    if !targets.is_empty() {
                        text.push_str(&format!(
                            "- {}: {}\n",
                            relation.field(),
                            single_line(&targets.join(", "))
                        ));
                    }
                }
                text.push_str(&format!(
                    "- Root: `{}`\n",
                    single_line(&crate::store::path_text(&self.repository.root))
                ));
                text.push_str("\n---\n\n");
                text.push_str(&match &document.body {
                    Some(body) if body.trim().is_empty() => "_Empty body_".into(),
                    Some(body) => sanitize(body),
                    None => "**Body unavailable. See findings.**".into(),
                });
                text
            }
            Target::Section(index) => format!(
                "# {}\n\n{} hierarchy roots. Select an entity to read it; expand it to follow labeled incoming and outgoing relationships.\n\n`↩` marks a return to an entity already in this branch. Shared entities can appear in several branches.\n\nRoot: `{}`\n\nGraph and local links have been checked; contract schemas and prose consistency have not. Press ! to inspect findings.",
                SECTIONS[index],
                self.tree.roots[index].len(),
                single_line(&self.repository.root.to_string_lossy())
            ),
            Target::Terminal(index) => {
                let edge = &self.repository.edges[index].edge;
                format!(
                    "# Terminal reference\n\n- Source: {}\n- Target: {}\n- Relation: {}\n- Resolution: {:?}\n- Destination: {}\n- Target path: {}\n- Location: {}:{}:{}\n\nThis edge is visible but is not followed. Inspect findings for invalid, missing, or ambiguous targets.",
                    single_line(&edge.source),
                    single_line(edge.target.as_deref().unwrap_or("file")),
                    edge.relation.field(),
                    edge.resolution,
                    single_line(edge.destination.as_deref().unwrap_or("none")),
                    single_line(edge.target_path.as_deref().unwrap_or("unresolved")),
                    single_line(&edge.location.path),
                    edge.location.line,
                    edge.location.column
                )
            }
        }
    }

    fn findings_markdown(&self) -> String {
        let mut text = format!(
            "# Structural findings\n\nRoot: `{}`\n\nGraph and local links checked. Contract schemas and semantic consistency unchecked.\n\n",
            single_line(&self.repository.root.to_string_lossy())
        );
        if self.repository.findings.is_empty() {
            text.push_str("No structural findings.\n");
        }
        for finding in &self.repository.findings {
            text.push_str(&format!(
                "## {}\n\n{}:{}:{}\n\n{}\n\n",
                finding.code,
                single_line(&finding.location.path),
                finding.location.line,
                finding.location.column,
                sanitize(&finding.message)
            ));
            if !finding.related.is_empty() {
                text.push_str(&format!(
                    "Related: {}\n\n",
                    single_line(&finding.related.join(", "))
                ));
            }
        }
        text
    }

    fn base_style(&self) -> Style {
        if self.light {
            Style::default().fg(Color::Black).bg(Color::White)
        } else {
            Style::default().fg(Color::Gray).bg(Color::Black)
        }
    }
}

pub fn sanitize(source: &str) -> String {
    source
        .chars()
        .filter(|character| *character == '\n' || *character == '\t' || !character.is_control())
        .collect()
}
fn single_line(source: &str) -> String {
    sanitize(source).replace(['\n', '\t'], " ")
}
fn kind(kind: crate::model::EntityType) -> &'static str {
    match kind {
        crate::model::EntityType::Capability => "capability",
        crate::model::EntityType::Requirement => "requirement",
        crate::model::EntityType::Assumption => "assumption",
    }
}

#[derive(Clone)]
struct MarkdownStyle(bool);
impl tui_markdown::StyleSheet for MarkdownStyle {
    fn heading(&self, _level: u8) -> Style {
        Style::default()
            .fg(if self.0 { Color::Blue } else { Color::Cyan })
            .add_modifier(Modifier::BOLD)
    }
    fn code(&self) -> Style {
        Style::default().fg(if self.0 {
            Color::Magenta
        } else {
            Color::Yellow
        })
    }
    fn link(&self) -> Style {
        Style::default()
            .fg(Color::Blue)
            .add_modifier(Modifier::UNDERLINED)
    }
    fn heading_marker(&self, _level: u8) -> &str {
        ""
    }
}
