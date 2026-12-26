package main

import (
	"fmt"
	"strings"
)

var nginxDirectives = set(
	"user", "worker_processes", "worker_connections", "pid", "error_log",
	"events", "http", "server", "location", "upstream", "if", "map",
	"types", "limit_req_zone", "limit_conn_zone", "geo", "split_clients",
	"include", "listen", "server_name", "root", "alias", "index",
	"try_files", "return", "rewrite", "proxy_pass", "proxy_set_header",
	"proxy_http_version", "proxy_connect_timeout", "proxy_read_timeout",
	"proxy_send_timeout", "proxy_buffering", "proxy_cache",
	"proxy_redirect", "proxy_hide_header", "fastcgi_pass",
	"fastcgi_param", "fastcgi_index", "uwsgi_pass", "scgi_pass",
	"grpc_pass", "access_log", "log_format", "sendfile", "tcp_nopush",
	"tcp_nodelay", "keepalive_timeout", "keepalive_requests",
	"client_max_body_size", "client_body_buffer_size", "gzip", "gzip_types",
	"gzip_min_length", "gzip_comp_level", "gzip_vary", "gzip_proxied",
	"ssl_certificate", "ssl_certificate_key", "ssl_protocols",
	"ssl_ciphers", "ssl_prefer_server_ciphers", "ssl_session_cache",
	"ssl_session_timeout", "ssl_stapling", "ssl_stapling_verify",
	"ssl_trusted_certificate", "ssl_dhparam", "add_header",
	"expires", "etag", "auth_basic", "auth_basic_user_file",
	"allow", "deny", "satisfy", "limit_req", "limit_conn",
	"limit_rate", "resolver", "set", "break", "internal",
	"default_type", "charset", "server_tokens", "port_in_redirect",
	"absolute_redirect", "underscores_in_headers", "variables_hash_max_size",
	"types_hash_max_size", "server_names_hash_bucket_size",
	"client_header_buffer_size", "large_client_header_buffers",
	"open_file_cache", "open_file_cache_valid", "aio", "directio",
	"send_timeout", "reset_timedout_connection", "lingering_timeout",
	"chunked_transfer_encoding", "proxy_request_buffering",
	"proxy_socket_keepalive", "proxy_next_upstream",
	"fastcgi_read_timeout", "fastcgi_send_timeout",
	"fastcgi_connect_timeout", "fastcgi_buffer_size", "fastcgi_buffers",
	"fastcgi_cache", "fastcgi_split_path_info", "memcached_pass",
	"perl", "perl_set", "echo", "more_set_headers", "real_ip_header",
	"set_real_ip_from", "real_ip_recursive", "http2", "http3",
	"quic_retry", "ssl_early_data", "auth_request", "mirror",
	"sub_filter", "sub_filter_once", "image_filter", "dav_methods",
	"create_full_put_path", "dav_access", "flv", "mp4", "random_index",
	"sliced", "slice", "auth_jwt", "keyval_zone", "zone", "state",
	"least_conn", "ip_hash", "hash", "random", "keepalive",
	"sticky", "ntlm", "queue", "slow_start", "max_conns",
	"health_check", "match", "resolver_timeout", "valid_referers",
	"referer_hash_max_size", "secure_link", "secure_link_md5",
	"secure_link_secret", "xslt_stylesheet", "xslt_string_param",
	"xslt_param", "perl_modules", "env", "load_module", "daemon",
	"master_process", "timer_resolution", "worker_priority",
	"worker_cpu_affinity", "worker_rlimit_nofile", "working_directory",
	"lock_file", "accept_mutex", "accept_mutex_delay", "multi_accept",
	"use", "debug_connection", "thread_pool", "pcre_jit",
)

var nginxBlockDirectives = set(
	"events", "http", "server", "location", "upstream", "if", "map",
	"types", "geo", "split_clients", "limit_except", "stream", "mail",
	"match", "keyval_zone",
)

func checkNginx(lines []string) []Finding {
	var findings []Finding
	depth := 0
	for i, raw := range lines {
		lineNo := i + 1
		line := strings.TrimSpace(raw)
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		if line == "}" {
			depth--
			if depth < 0 {
				findings = append(findings, Finding{
					Line: lineNo, Text: line,
					Message: "closing brace without a matching opening brace",
				})
				depth = 0
			}
			continue
		}
		fields := strings.Fields(line)
		directive := fields[0]
		opens := strings.HasSuffix(line, "{")
		if opens {
			depth++
		}
		if !nginxDirectives[directive] {
			if s := suggest(directive, mapKeys(nginxDirectives)); s != "" {
				findings = append(findings, Finding{
					Line: lineNo, Text: line,
					Message:    fmt.Sprintf("possible typo: unknown directive %q", directive),
					Suggestion: fmt.Sprintf("change %q to %q", directive, s),
				})
			}
			continue
		}
		if nginxBlockDirectives[directive] {
			if !opens {
				findings = append(findings, Finding{
					Line: lineNo, Text: line,
					Message: fmt.Sprintf("%s opens a block and needs { at the end of the line", directive),
				})
			}
			continue
		}
		if !strings.HasSuffix(line, ";") && !opens {
			findings = append(findings, Finding{
				Line: lineNo, Text: line,
				Message:    "missing semicolon at the end of the directive",
				Suggestion: "add ; at the end",
			})
		}
	}
	if depth > 0 {
		findings = append(findings, Finding{
			Line: len(lines), Text: "end of file",
			Message: fmt.Sprintf("%d block(s) never closed, missing }", depth),
		})
	}
	return findings
}
