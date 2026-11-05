//! Read-only terminal reader. Preview, navigation and scrolling techniques are
//! adapted from ticket-browser; see third-party/ticket-browser-LICENSE.
mod app;
mod tree;

use crate::{
    graph::Repository,
    store::{self, LoadMode},
};
use crossterm::event::{self, Event, KeyEventKind};
use std::{
    io::{self, IsTerminal},
    path::Path,
    time::Duration,
};

pub fn run(root: Option<&Path>, light: bool) -> io::Result<()> {
    if !io::stdin().is_terminal() || !io::stdout().is_terminal() {
        return Err(io::Error::other(
            "intent browse requires an interactive terminal",
        ));
    }
    let root = store::discover(root)?;
    let mut app = app::App::new(Repository::load(root, LoadMode::Full), light);
    ratatui::run(|terminal| -> io::Result<()> {
        loop {
            terminal.draw(|frame| app.draw(frame))?;
            if event::poll(Duration::from_millis(100))?
                && let Event::Key(key) = event::read()?
                && key.kind != KeyEventKind::Release
                && app.key(key)
            {
                break;
            }
        }
        Ok(())
    })
}

#[cfg(test)]
mod tests;
