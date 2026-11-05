//! Read-only localhost server and embedded browser assets.
mod snapshot;

use crate::store;
use axum::{
    Json, Router,
    body::Body,
    extract::{Query, State},
    http::{StatusCode, header},
    middleware::{self, Next},
    response::{IntoResponse, Response},
    routing::get,
};
use serde::Deserialize;
use serde_json::{Value, json};
use snapshot::Snapshot;
use std::{
    io,
    path::{Path, PathBuf},
    sync::{Arc, RwLock},
};

struct Reader {
    snapshot: RwLock<Snapshot>,
    refresh: tokio::sync::Mutex<()>,
}
impl Reader {
    fn new(snapshot: Snapshot) -> Self {
        Self {
            snapshot: RwLock::new(snapshot),
            refresh: tokio::sync::Mutex::new(()),
        }
    }
}
type Shared = Arc<Reader>;
type ApiResult = Result<Json<Value>, (StatusCode, Json<Value>)>;

pub fn serve(root: Option<&Path>, port: u16) -> io::Result<()> {
    let root = store::discover(root)?;
    let snapshot = Snapshot::load(root, 1)?;
    tokio::runtime::Builder::new_multi_thread()
        .worker_threads(2)
        .enable_all()
        .build()?
        .block_on(async {
            let listener =
                tokio::net::TcpListener::bind((std::net::Ipv4Addr::LOCALHOST, port)).await?;
            println!("Intent reader: http://{}", listener.local_addr()?);
            println!("Press Ctrl-C to stop. Specification files are read only.");
            axum::serve(listener, router(Arc::new(Reader::new(snapshot))))
                .with_graceful_shutdown(async {
                    let _ = tokio::signal::ctrl_c().await;
                })
                .await
        })
}

fn router(state: Shared) -> Router {
    Router::new()
        .route(
            "/",
            get(|| async {
                asset(
                    "text/html; charset=utf-8",
                    include_bytes!("../../web/index.html"),
                )
            }),
        )
        .route(
            "/assets/app.js",
            get(|| async {
                asset(
                    "text/javascript; charset=utf-8",
                    include_bytes!("../../web/dist/app.js"),
                )
            }),
        )
        .route(
            "/assets/app.css",
            get(|| async {
                asset(
                    "text/css; charset=utf-8",
                    include_bytes!("../../web/dist/app.css"),
                )
            }),
        )
        .route(
            "/assets/licenses.txt",
            get(|| async {
                asset(
                    "text/plain; charset=utf-8",
                    include_bytes!("../../web/dist/licenses.txt"),
                )
            }),
        )
        .route(
            "/assets/app.js.LEGAL.txt",
            get(|| async {
                asset(
                    "text/plain; charset=utf-8",
                    include_bytes!("../../web/dist/app.js.LEGAL.txt"),
                )
            }),
        )
        .route(
            "/assets/app.css.LEGAL.txt",
            get(|| async {
                asset(
                    "text/plain; charset=utf-8",
                    include_bytes!("../../web/dist/app.css.LEGAL.txt"),
                )
            }),
        )
        .route("/api/graph", get(graph))
        .route("/api/search", get(search))
        .route("/api/document", get(document))
        .route("/api/link", get(link))
        .route("/api/content", get(content))
        .fallback(|| async { failure(StatusCode::NOT_FOUND, "Not found").into_response() })
        .layer(middleware::from_fn(headers))
        .with_state(state)
}

fn asset(content_type: &'static str, bytes: &'static [u8]) -> Response {
    ([(header::CONTENT_TYPE, content_type)], bytes).into_response()
}

async fn headers(request: axum::extract::Request, next: Next) -> Response {
    let host_valid = request.headers().get(header::HOST).is_none_or(|host| {
        host.to_str()
            .ok()
            .and_then(|host| host.parse::<axum::http::uri::Authority>().ok())
            .is_some_and(|authority| {
                matches!(
                    authority.host().trim_matches(['[', ']']),
                    "localhost" | "127.0.0.1" | "::1"
                )
            })
    });
    if !host_valid {
        return failure(
            StatusCode::FORBIDDEN,
            "The reader accepts localhost hosts only",
        )
        .into_response();
    }
    let mut response = next.run(request).await;
    let headers = response.headers_mut();
    headers.insert(header::CONTENT_SECURITY_POLICY, "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'".parse().unwrap());
    headers.insert(header::X_CONTENT_TYPE_OPTIONS, "nosniff".parse().unwrap());
    headers.insert(header::REFERRER_POLICY, "no-referrer".parse().unwrap());
    headers.insert(header::CACHE_CONTROL, "no-store".parse().unwrap());
    response
}

#[derive(Deserialize)]
struct GraphQuery {
    refresh: Option<bool>,
}
async fn graph(State(state): State<Shared>, Query(query): Query<GraphQuery>) -> ApiResult {
    if query.refresh.unwrap_or(false) {
        let _refresh = state.refresh.lock().await;
        let (root, revision) = {
            let snapshot = state.snapshot.read().unwrap();
            (snapshot.repository.root.clone(), snapshot.revision + 1)
        };
        let updated = tokio::task::spawn_blocking(move || Snapshot::load(root, revision))
            .await
            .map_err(|error| failure(StatusCode::INTERNAL_SERVER_ERROR, &error.to_string()))?
            .map_err(|error| {
                failure(
                    StatusCode::SERVICE_UNAVAILABLE,
                    &format!(
                        "Could not refresh; the previous snapshot is still available: {error}"
                    ),
                )
            })?;
        *state.snapshot.write().unwrap() = updated;
    }
    Ok(Json(state.snapshot.read().unwrap().graph()))
}

#[derive(Deserialize)]
struct SearchQuery {
    q: String,
}
async fn search(State(state): State<Shared>, Query(query): Query<SearchQuery>) -> ApiResult {
    Ok(Json(
        json!({"keys": state.snapshot.read().unwrap().search(&query.q)}),
    ))
}

#[derive(Deserialize)]
struct DocumentQuery {
    key: String,
}
async fn document(State(state): State<Shared>, Query(query): Query<DocumentQuery>) -> ApiResult {
    state
        .snapshot
        .read()
        .unwrap()
        .document(&query.key)
        .map(Json)
        .map_err(|error| failure(StatusCode::NOT_FOUND, &error))
}

#[derive(Deserialize)]
struct LinkQuery {
    source: String,
    destination: String,
}
async fn link(State(state): State<Shared>, Query(query): Query<LinkQuery>) -> ApiResult {
    state
        .snapshot
        .read()
        .unwrap()
        .link(&query.source, &query.destination)
        .map(Json)
        .map_err(|error| failure(StatusCode::NOT_FOUND, &error))
}

async fn content(State(state): State<Shared>, Query(query): Query<DocumentQuery>) -> Response {
    let path: Option<PathBuf> = state
        .snapshot
        .read()
        .unwrap()
        .files
        .get(&query.key)
        .cloned();
    let Some(path) = path else {
        return failure(StatusCode::NOT_FOUND, "Unknown file").into_response();
    };
    if snapshot::language(&path) != "image" {
        return failure(
            StatusCode::BAD_REQUEST,
            "Only image content is served directly",
        )
        .into_response();
    }
    if path.canonicalize().ok().as_ref() != Some(&path) {
        return failure(
            StatusCode::NOT_FOUND,
            "The file target changed; refresh the specification",
        )
        .into_response();
    }
    match std::fs::metadata(&path).and_then(|metadata| {
        if metadata.len() > 8 * 1024 * 1024 {
            Err(io::Error::other("Image exceeds 8 MiB"))
        } else {
            std::fs::read(&path)
        }
    }) {
        Ok(bytes) => {
            let mime = match path
                .extension()
                .and_then(|value| value.to_str())
                .unwrap_or("")
                .to_ascii_lowercase()
                .as_str()
            {
                "svg" => "image/svg+xml",
                "png" => "image/png",
                "gif" => "image/gif",
                "webp" => "image/webp",
                _ => "image/jpeg",
            };
            ([(header::CONTENT_TYPE, mime)], Body::from(bytes)).into_response()
        }
        Err(error) => failure(StatusCode::NOT_FOUND, &error.to_string()).into_response(),
    }
}

fn failure(status: StatusCode, message: &str) -> (StatusCode, Json<Value>) {
    (status, Json(json!({"error": message})))
}

#[cfg(test)]
mod tests;
