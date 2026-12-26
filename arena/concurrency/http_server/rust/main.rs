use std::env;
use std::io::{BufRead, BufReader, Read, Write};
use std::net::{SocketAddr, TcpListener, TcpStream};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex};
use std::thread;
use std::time::Instant;

struct JsonMsg<'a> {
    message: &'a str,
    id: i32,
}

fn marshal_json(msg: &JsonMsg<'_>) -> String {
    let mut out = String::with_capacity(64);
    out.push_str("{\"message\":\"");
    for ch in msg.message.chars() {
        if ch == '"' || ch == '\\' {
            out.push('\\');
        }
        out.push(ch);
    }
    out.push_str("\",\"id\":");
    out.push_str(&msg.id.to_string());
    out.push('}');
    out
}

fn fnv1a_update(mut h: u64, bytes: &[u8]) -> u64 {
    for &b in bytes {
        h ^= b as u64;
        h = h.wrapping_mul(1_099_511_628_211);
    }
    h
}

fn compute_checksum(expected: &[u8], total: usize) -> String {
    let mut h: u64 = 14_695_981_039_346_656_037;
    h = fnv1a_update(h, expected);
    let suffix = format!(":{}", total);
    h = fnv1a_update(h, suffix.as_bytes());
    format!("{:016x}", h)
}

fn handle_connection(stream: TcpStream) {
    let _ = stream.set_nodelay(true);
    let mut writer = match stream.try_clone() {
        Ok(s) => s,
        Err(_) => return,
    };
    let mut reader = BufReader::with_capacity(4096, stream);
    let mut req_line = String::with_capacity(128);
    let mut hdr_line = String::with_capacity(128);
    let mut resp_buf = String::with_capacity(256);

    const PLAIN_RESP: &[u8] = b"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 13\r\nConnection: keep-alive\r\n\r\nHello, World!";
    const NOT_FOUND: &[u8] = b"HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\nConnection: close\r\n\r\n";

    loop {
        req_line.clear();
        match reader.read_line(&mut req_line) {
            Ok(0) | Err(_) => break,
            Ok(_) => {}
        }
        let trimmed = req_line.trim_end_matches(&['\r', '\n'][..]);
        if trimmed.is_empty() {
            continue;
        }
        let path = trimmed.split_whitespace().nth(1).unwrap_or("");

        let mut close_conn = false;
        loop {
            hdr_line.clear();
            match reader.read_line(&mut hdr_line) {
                Ok(0) | Err(_) => {
                    close_conn = true;
                    break;
                }
                Ok(_) => {
                    let h = hdr_line.trim_end_matches(&['\r', '\n'][..]);
                    if h.is_empty() {
                        break;
                    }
                    if h.len() > 11 && h[..11].eq_ignore_ascii_case("connection:") {
                        if h[11..].to_ascii_lowercase().contains("close") {
                            close_conn = true;
                        }
                    }
                }
            }
        }

        if path == "/plaintext" {
            if writer.write_all(PLAIN_RESP).is_err() {
                break;
            }
        } else if path == "/json" {
            let body = marshal_json(&JsonMsg {
                message: "Hello, World!",
                id: 42,
            });
            resp_buf.clear();
            resp_buf.push_str("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: ");
            resp_buf.push_str(&body.len().to_string());
            resp_buf.push_str("\r\nConnection: keep-alive\r\n\r\n");
            resp_buf.push_str(&body);
            if writer.write_all(resp_buf.as_bytes()).is_err() {
                break;
            }
        } else {
            let _ = writer.write_all(NOT_FOUND);
            break;
        }
        if close_conn {
            break;
        }
    }
}

struct KeepAliveClient {
    addr: SocketAddr,
    conn: Option<(BufReader<TcpStream>, TcpStream)>,
}

impl KeepAliveClient {
    fn new(addr: SocketAddr) -> Self {
        Self { addr, conn: None }
    }

    fn get(&mut self, req_bytes: &[u8], body_out: &mut Vec<u8>) -> Result<u16, String> {
        let mut last_err = String::new();
        for _ in 0..2 {
            if self.conn.is_none() {
                match TcpStream::connect(self.addr) {
                    Ok(s) => {
                        let _ = s.set_nodelay(true);
                        match s.try_clone() {
                            Ok(w) => self.conn = Some((BufReader::with_capacity(4096, s), w)),
                            Err(e) => {
                                last_err = e.to_string();
                                continue;
                            }
                        }
                    }
                    Err(e) => {
                        last_err = e.to_string();
                        continue;
                    }
                }
            }

            let res = {
                let (reader, writer) = self.conn.as_mut().unwrap();
                (|| -> Result<(u16, bool), String> {
                    writer.write_all(req_bytes).map_err(|e| e.to_string())?;
                    let mut status_line = String::new();
                    let n = reader.read_line(&mut status_line).map_err(|e| e.to_string())?;
                    if n == 0 {
                        return Err("eof reading status".to_string());
                    }
                    let code = status_line
                        .split_whitespace()
                        .nth(1)
                        .and_then(|s| s.parse::<u16>().ok())
                        .ok_or_else(|| format!("bad status line: {}", status_line))?;

                    let mut content_len: usize = 0;
                    let mut close_after = false;
                    let mut hdr = String::new();
                    loop {
                        hdr.clear();
                        let hn = reader.read_line(&mut hdr).map_err(|e| e.to_string())?;
                        if hn == 0 {
                            return Err("eof reading headers".to_string());
                        }
                        let h = hdr.trim_end_matches(&['\r', '\n'][..]);
                        if h.is_empty() {
                            break;
                        }
                        if h.len() > 15 && h[..15].eq_ignore_ascii_case("content-length:") {
                            content_len = h[15..].trim().parse::<usize>().unwrap_or(0);
                        } else if h.len() > 11 && h[..11].eq_ignore_ascii_case("connection:") {
                            if h[11..].to_ascii_lowercase().contains("close") {
                                close_after = true;
                            }
                        }
                    }
                    body_out.resize(content_len, 0);
                    reader.read_exact(body_out).map_err(|e| e.to_string())?;
                    Ok((code, close_after))
                })()
            };

            match res {
                Ok((code, close_after)) => {
                    if close_after {
                        self.conn = None;
                    }
                    return Ok(code);
                }
                Err(e) => {
                    last_err = e;
                    self.conn = None;
                }
            }
        }
        Err(last_err)
    }
}

struct LoadStats {
    checksum: String,
    total_reqs: usize,
    elapsed_ns: u128,
    qps: f64,
    p50_us: u64,
    p99_us: u64,
}

fn run_load(
    addr: SocketAddr,
    path: &str,
    expected: &'static [u8],
    workers: usize,
    reqs_per_worker: usize,
) -> LoadStats {
    let req_bytes = Arc::new(
        format!(
            "GET {} HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: keep-alive\r\n\r\n",
            path
        )
        .into_bytes(),
    );

    // Warmup probe guarantees server accept loop is active before load starts.
    {
        let mut warm = KeepAliveClient::new(addr);
        let mut body = Vec::new();
        let status = warm.get(&req_bytes, &mut body).expect("warmup failed");
        assert_eq!(status, 200, "warmup status != 200");
    }

    let total = workers * reqs_per_worker;
    let start = Instant::now();
    let mut handles = Vec::with_capacity(workers);

    for _ in 0..workers {
        let req = Arc::clone(&req_bytes);
        handles.push(thread::spawn(move || {
            let mut client = KeepAliveClient::new(addr);
            let mut lats = Vec::with_capacity(reqs_per_worker);
            let mut body = Vec::with_capacity(64);
            for _ in 0..reqs_per_worker {
                let t0 = Instant::now();
                let status = client.get(&req, &mut body).expect("request failed");
                assert_eq!(status, 200, "unexpected status {}", status);
                let trimmed = trim_ascii(&body);
                assert_eq!(trimmed, expected, "unexpected body");
                lats.push(t0.elapsed().as_micros() as u64);
            }
            lats
        }));
    }

    let mut all = Vec::with_capacity(total);
    for h in handles {
        all.extend(h.join().expect("worker join"));
    }
    let elapsed_ns = start.elapsed().as_nanos();
    all.sort_unstable();

    let p50 = all[all.len() * 50 / 100];
    let p99 = all[all.len() * 99 / 100];
    let qps = if elapsed_ns > 0 {
        (total as f64) / ((elapsed_ns as f64) * 1e-9)
    } else {
        0.0
    };

    LoadStats {
        checksum: compute_checksum(expected, total),
        total_reqs: total,
        elapsed_ns,
        qps,
        p50_us: p50,
        p99_us: p99,
    }
}

fn trim_ascii(mut s: &[u8]) -> &[u8] {
    while let Some(&b) = s.first() {
        if b.is_ascii_whitespace() {
            s = &s[1..];
        } else {
            break;
        }
    }
    while let Some(&b) = s.last() {
        if b.is_ascii_whitespace() {
            s = &s[..s.len() - 1];
        } else {
            break;
        }
    }
    s
}

fn main() {
    let listener = TcpListener::bind("127.0.0.1:0").expect("bind");
    let addr = listener.local_addr().expect("local_addr");

    let stop = Arc::new(AtomicBool::new(false));
    let conn_threads = Arc::new(Mutex::new(Vec::new()));

    let stop_srv = Arc::clone(&stop);
    let conns_srv = Arc::clone(&conn_threads);
    let accept_thread = thread::spawn(move || {
        for incoming in listener.incoming() {
            if stop_srv.load(Ordering::Acquire) {
                break;
            }
            if let Ok(stream) = incoming {
                if stop_srv.load(Ordering::Acquire) {
                    break;
                }
                let h = thread::spawn(move || handle_connection(stream));
                conns_srv.lock().expect("conns lock").push(h);
            } else {
                break;
            }
        }
    });

    let mut workers: usize = 16;
    let mut reqs_per_worker: usize = 400;
    if env::var("BENCH_QUICK").ok().as_deref() == Some("1") {
        workers = 8;
        reqs_per_worker = 150;
    }

    let plain = run_load(addr, "/plaintext", b"Hello, World!", workers, reqs_per_worker);
    println!(
        "RESULT http_plaintext checksum={} ops={} elapsed_ns={} qps={:.0} p50_us={} p99_us={}",
        plain.checksum, plain.total_reqs, plain.elapsed_ns, plain.qps, plain.p50_us, plain.p99_us
    );

    let js = run_load(
        addr,
        "/json",
        br#"{"message":"Hello, World!","id":42}"#,
        workers,
        reqs_per_worker,
    );
    println!(
        "RESULT http_json checksum={} ops={} elapsed_ns={} qps={:.0} p50_us={} p99_us={}",
        js.checksum, js.total_reqs, js.elapsed_ns, js.qps, js.p50_us, js.p99_us
    );

    println!("CHECKSUM {}_{}", plain.checksum, js.checksum);

    stop.store(true, Ordering::Release);
    let _ = TcpStream::connect(addr);
    accept_thread.join().expect("accept join");
    let handles: Vec<_> = conn_threads.lock().expect("conns lock").drain(..).collect();
    for h in handles {
        let _ = h.join();
    }
}
