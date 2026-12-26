#include <arpa/inet.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <signal.h>
#include <sys/socket.h>
#include <unistd.h>

#include <algorithm>
#include <atomic>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <mutex>
#include <string>
#include <string_view>
#include <thread>
#include <vector>

namespace {

struct JsonMsg {
    std::string message;
    int id;
};

// Serialize JsonMsg on each /json request (mirrors Go's json.Marshal).
std::string marshal_json(const JsonMsg& msg) {
    std::string out;
    out.reserve(64);
    out += "{\"message\":\"";
    for (char c : msg.message) {
        if (c == '"' || c == '\\') {
            out.push_back('\\');
        }
        out.push_back(c);
    }
    out += "\",\"id\":";
    out += std::to_string(msg.id);
    out.push_back('}');
    return out;
}

uint64_t fnv1a_update(uint64_t h, const void* data, std::size_t n) {
    const auto* p = static_cast<const unsigned char*>(data);
    for (std::size_t i = 0; i < n; ++i) {
        h ^= static_cast<uint64_t>(p[i]);
        h *= 1099511628211ULL;
    }
    return h;
}

std::string compute_checksum(std::string_view expected, int total) {
    uint64_t h = 14695981039346656037ULL;
    h = fnv1a_update(h, expected.data(), expected.size());
    char suffix[32];
    int slen = std::snprintf(suffix, sizeof(suffix), ":%d", total);
    h = fnv1a_update(h, suffix, static_cast<std::size_t>(slen));
    char hex[17];
    std::snprintf(hex, sizeof(hex), "%016llx", static_cast<unsigned long long>(h));
    return std::string(hex);
}

void set_nodelay(int fd) {
    int one = 1;
    setsockopt(fd, IPPROTO_TCP, TCP_NODELAY, &one, sizeof(one));
}

bool write_all(int fd, const char* data, std::size_t len) {
    std::size_t off = 0;
    while (off < len) {
        ssize_t n = send(fd, data + off, len - off, 0);
        if (n <= 0) {
            return false;
        }
        off += static_cast<std::size_t>(n);
    }
    return true;
}

class SocketReader {
public:
    explicit SocketReader(int fd) : fd_(fd) {}

    bool read_line(std::string& line) {
        line.clear();
        for (;;) {
            for (std::size_t i = pos_; i < end_; ++i) {
                if (buf_[i] == '\n') {
                    line.append(buf_ + pos_, i - pos_);
                    pos_ = i + 1;
                    if (!line.empty() && line.back() == '\r') {
                        line.pop_back();
                    }
                    return true;
                }
            }
            if (pos_ < end_) {
                line.append(buf_ + pos_, end_ - pos_);
                pos_ = end_;
            }
            if (!refill()) {
                return !line.empty();
            }
        }
    }

    bool read_exact(std::size_t n, std::string& out) {
        out.clear();
        out.reserve(n);
        while (out.size() < n) {
            if (pos_ < end_) {
                std::size_t take = std::min(n - out.size(), end_ - pos_);
                out.append(buf_ + pos_, take);
                pos_ += take;
            } else if (!refill()) {
                return false;
            }
        }
        return true;
    }

private:
    bool refill() {
        ssize_t n = recv(fd_, buf_, sizeof(buf_), 0);
        if (n <= 0) {
            pos_ = end_ = 0;
            return false;
        }
        pos_ = 0;
        end_ = static_cast<std::size_t>(n);
        return true;
    }

    int fd_;
    char buf_[4096];
    std::size_t pos_ = 0;
    std::size_t end_ = 0;
};

void handle_connection(int client_fd) {
    set_nodelay(client_fd);
    SocketReader reader(client_fd);
    std::string req_line;
    std::string hdr_line;
    std::string resp;
    resp.reserve(256);

    static constexpr char kPlainResp[] =
        "HTTP/1.1 200 OK\r\n"
        "Content-Type: text/plain\r\n"
        "Content-Length: 13\r\n"
        "Connection: keep-alive\r\n"
        "\r\n"
        "Hello, World!";

    while (reader.read_line(req_line)) {
        if (req_line.empty()) {
            continue;
        }
        bool close_conn = false;
        while (reader.read_line(hdr_line)) {
            if (hdr_line.empty()) {
                break;
            }
            if (hdr_line.rfind("Connection:", 0) == 0 || hdr_line.rfind("connection:", 0) == 0) {
                if (hdr_line.find("close") != std::string::npos) {
                    close_conn = true;
                }
            }
        }

        // Parse request target from "METHOD PATH HTTP/1.x".
        std::size_t sp1 = req_line.find(' ');
        std::size_t sp2 = (sp1 == std::string::npos) ? std::string::npos : req_line.find(' ', sp1 + 1);
        std::string_view path;
        if (sp1 != std::string::npos && sp2 != std::string::npos) {
            path = std::string_view(req_line).substr(sp1 + 1, sp2 - sp1 - 1);
        }

        if (path == "/plaintext") {
            if (!write_all(client_fd, kPlainResp, sizeof(kPlainResp) - 1)) {
                break;
            }
        } else if (path == "/json") {
            std::string body = marshal_json(JsonMsg{"Hello, World!", 42});
            resp.clear();
            resp += "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: ";
            resp += std::to_string(body.size());
            resp += "\r\nConnection: keep-alive\r\n\r\n";
            resp += body;
            if (!write_all(client_fd, resp.data(), resp.size())) {
                break;
            }
        } else {
            static constexpr char kNotFound[] =
                "HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\nConnection: close\r\n\r\n";
            write_all(client_fd, kNotFound, sizeof(kNotFound) - 1);
            break;
        }
        if (close_conn) {
            break;
        }
    }
    close(client_fd);
}

int connect_loopback(uint16_t port) {
    int fd = socket(AF_INET, SOCK_STREAM, 0);
    if (fd < 0) {
        return -1;
    }
    set_nodelay(fd);
    sockaddr_in addr{};
    addr.sin_family = AF_INET;
    addr.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    addr.sin_port = htons(port);
    if (connect(fd, reinterpret_cast<sockaddr*>(&addr), sizeof(addr)) != 0) {
        close(fd);
        return -1;
    }
    return fd;
}

class KeepAliveClient {
public:
    explicit KeepAliveClient(uint16_t port) : port_(port) {}
    ~KeepAliveClient() { disconnect(); }

    bool get(const std::string& req_bytes, int& status_out, std::string& body_out) {
        for (int attempt = 0; attempt < 2; ++attempt) {
            if (fd_ < 0) {
                fd_ = connect_loopback(port_);
                if (fd_ < 0) {
                    continue;
                }
                reader_ = SocketReader(fd_);
            }
            if (!write_all(fd_, req_bytes.data(), req_bytes.size())) {
                disconnect();
                continue;
            }
            std::string status_line;
            if (!reader_.read_line(status_line)) {
                disconnect();
                continue;
            }
            int code = 0;
            std::size_t sp = status_line.find(' ');
            if (sp != std::string::npos) {
                code = std::atoi(status_line.c_str() + sp + 1);
            }
            std::size_t content_len = 0;
            bool close_after = false;
            std::string hdr;
            bool headers_ok = false;
            while (reader_.read_line(hdr)) {
                if (hdr.empty()) {
                    headers_ok = true;
                    break;
                }
                if (hdr.size() > 15 &&
                    (hdr.rfind("Content-Length:", 0) == 0 || hdr.rfind("content-length:", 0) == 0)) {
                    content_len = static_cast<std::size_t>(std::strtoull(hdr.c_str() + 15, nullptr, 10));
                } else if (hdr.rfind("Connection:", 0) == 0 || hdr.rfind("connection:", 0) == 0) {
                    if (hdr.find("close") != std::string::npos) {
                        close_after = true;
                    }
                }
            }
            if (!headers_ok || !reader_.read_exact(content_len, body_out)) {
                disconnect();
                continue;
            }
            if (close_after) {
                disconnect();
            }
            status_out = code;
            return true;
        }
        return false;
    }

private:
    void disconnect() {
        if (fd_ >= 0) {
            close(fd_);
            fd_ = -1;
        }
    }

    uint16_t port_;
    int fd_ = -1;
    SocketReader reader_{-1};
};

std::string_view trim_space(std::string_view s) {
    while (!s.empty() && (s.front() == ' ' || s.front() == '\t' || s.front() == '\r' || s.front() == '\n')) {
        s.remove_prefix(1);
    }
    while (!s.empty() && (s.back() == ' ' || s.back() == '\t' || s.back() == '\r' || s.back() == '\n')) {
        s.remove_suffix(1);
    }
    return s;
}

struct LoadStats {
    std::string checksum;
    int total_reqs = 0;
    int64_t elapsed_ns = 0;
    double qps = 0.0;
    int64_t p50_us = 0;
    int64_t p99_us = 0;
};

LoadStats run_load(uint16_t port, std::string_view path, std::string_view expected,
                   int workers, int reqs_per_worker) {
    std::string req_bytes;
    req_bytes += "GET ";
    req_bytes += path;
    req_bytes += " HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: keep-alive\r\n\r\n";

    // Warmup probe guarantees accept loop is active.
    {
        KeepAliveClient warm(port);
        int status = 0;
        std::string body;
        if (!warm.get(req_bytes, status, body) || status != 200) {
            std::fprintf(stderr, "warmup failed for %.*s\n",
                         static_cast<int>(path.size()), path.data());
            std::exit(1);
        }
    }

    int total = workers * reqs_per_worker;
    std::vector<std::vector<int64_t>> latencies(static_cast<std::size_t>(workers),
                                                std::vector<int64_t>(static_cast<std::size_t>(reqs_per_worker)));
    std::vector<std::thread> threads;
    threads.reserve(static_cast<std::size_t>(workers));

    auto start = std::chrono::steady_clock::now();
    for (int w = 0; w < workers; ++w) {
        threads.emplace_back([&, w] {
            KeepAliveClient client(port);
            auto& lats = latencies[static_cast<std::size_t>(w)];
            std::string body;
            for (int i = 0; i < reqs_per_worker; ++i) {
                auto t0 = std::chrono::steady_clock::now();
                int status = 0;
                if (!client.get(req_bytes, status, body)) {
                    std::fprintf(stderr, "request failed\n");
                    std::exit(1);
                }
                if (status != 200) {
                    std::fprintf(stderr, "unexpected status %d\n", status);
                    std::exit(1);
                }
                if (trim_space(body) != expected) {
                    std::fprintf(stderr, "unexpected body '%s'\n", body.c_str());
                    std::exit(1);
                }
                lats[static_cast<std::size_t>(i)] =
                    std::chrono::duration_cast<std::chrono::microseconds>(
                        std::chrono::steady_clock::now() - t0)
                        .count();
            }
        });
    }
    for (auto& t : threads) {
        t.join();
    }
    int64_t elapsed_ns = std::chrono::duration_cast<std::chrono::nanoseconds>(
                             std::chrono::steady_clock::now() - start)
                             .count();

    std::vector<int64_t> all;
    all.reserve(static_cast<std::size_t>(total));
    for (const auto& lats : latencies) {
        all.insert(all.end(), lats.begin(), lats.end());
    }
    std::sort(all.begin(), all.end());

    LoadStats st;
    st.checksum = compute_checksum(expected, total);
    st.total_reqs = total;
    st.elapsed_ns = elapsed_ns;
    st.qps = (elapsed_ns > 0) ? (static_cast<double>(total) / (static_cast<double>(elapsed_ns) * 1e-9)) : 0.0;
    st.p50_us = all[static_cast<std::size_t>(total) * 50 / 100];
    st.p99_us = all[static_cast<std::size_t>(total) * 99 / 100];
    return st;
}

} // namespace

int main() {
    signal(SIGPIPE, SIG_IGN);

    int listen_fd = socket(AF_INET, SOCK_STREAM, 0);
    if (listen_fd < 0) {
        std::perror("socket");
        return 1;
    }
    int one = 1;
    setsockopt(listen_fd, SOL_SOCKET, SO_REUSEADDR, &one, sizeof(one));

    sockaddr_in addr{};
    addr.sin_family = AF_INET;
    addr.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    addr.sin_port = 0;
    if (bind(listen_fd, reinterpret_cast<sockaddr*>(&addr), sizeof(addr)) != 0) {
        std::perror("bind");
        close(listen_fd);
        return 1;
    }
    socklen_t addr_len = sizeof(addr);
    if (getsockname(listen_fd, reinterpret_cast<sockaddr*>(&addr), &addr_len) != 0) {
        std::perror("getsockname");
        close(listen_fd);
        return 1;
    }
    uint16_t port = ntohs(addr.sin_port);
    if (listen(listen_fd, 128) != 0) {
        std::perror("listen");
        close(listen_fd);
        return 1;
    }

    std::atomic<bool> stop{false};
    std::vector<std::thread> conn_threads;
    std::mutex conn_mu;

    std::thread accept_thread([&] {
        while (!stop.load(std::memory_order_acquire)) {
            int cfd = accept(listen_fd, nullptr, nullptr);
            if (cfd < 0) {
                break;
            }
            if (stop.load(std::memory_order_acquire)) {
                close(cfd);
                break;
            }
            std::lock_guard<std::mutex> lk(conn_mu);
            conn_threads.emplace_back(handle_connection, cfd);
        }
    });

    int workers = 16;
    int reqs_per_worker = 400;
    if (const char* q = std::getenv("BENCH_QUICK"); q != nullptr && std::strcmp(q, "1") == 0) {
        workers = 8;
        reqs_per_worker = 150;
    }

    LoadStats plain = run_load(port, "/plaintext", "Hello, World!", workers, reqs_per_worker);
    std::printf("RESULT http_plaintext checksum=%s ops=%d elapsed_ns=%lld qps=%.0f p50_us=%lld p99_us=%lld\n",
                plain.checksum.c_str(), plain.total_reqs,
                static_cast<long long>(plain.elapsed_ns), plain.qps,
                static_cast<long long>(plain.p50_us), static_cast<long long>(plain.p99_us));

    LoadStats js = run_load(port, "/json", "{\"message\":\"Hello, World!\",\"id\":42}", workers, reqs_per_worker);
    std::printf("RESULT http_json checksum=%s ops=%d elapsed_ns=%lld qps=%.0f p50_us=%lld p99_us=%lld\n",
                js.checksum.c_str(), js.total_reqs,
                static_cast<long long>(js.elapsed_ns), js.qps,
                static_cast<long long>(js.p50_us), static_cast<long long>(js.p99_us));

    std::printf("CHECKSUM %s_%s\n", plain.checksum.c_str(), js.checksum.c_str());

    stop.store(true, std::memory_order_release);
    int wake = connect_loopback(port);
    if (wake >= 0) {
        close(wake);
    }
    shutdown(listen_fd, SHUT_RDWR);
    close(listen_fd);
    accept_thread.join();
    for (auto& t : conn_threads) {
        t.join();
    }
    return 0;
}
