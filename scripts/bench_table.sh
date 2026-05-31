#!/usr/bin/env zsh
set -euo pipefail

format="text"
if [[ ${1:-} == "--format" ]]; then
	if [[ -z ${2:-} ]]; then
		echo "missing value for --format (use: text|markdown)" >&2
		exit 1
	fi
	format="$2"
	if [[ "$format" != "text" && "$format" != "markdown" ]]; then
		echo "unsupported format: $format (use: text|markdown)" >&2
		exit 1
	fi
fi

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

go test -bench . -benchmem -run '^$' > "$tmp"

awk -v format="$format" '
/Benchmark/ {
	name=$1; ns=$3; b=$5; a=$7;
	gsub("Benchmark", "", name);
	sub(/-.*/, "", name);
	if (name == "Threaded") { io_t_ns=ns; io_t_b=b; io_t_a=a; }
	else if (name == "Async") { io_a_ns=ns; io_a_b=b; io_a_a=a; }
	else if (name == "ThreadedCPU") { ch_t_ns=ns; ch_t_b=b; ch_t_a=a; }
	else if (name == "AsyncCPU") { ch_a_ns=ns; ch_a_b=b; ch_a_a=a; }
	else if (name == "ThreadedCPULight") { cl_t_ns=ns; cl_t_b=b; cl_t_a=a; }
	else if (name == "AsyncCPULight") { cl_a_ns=ns; cl_a_b=b; cl_a_a=a; }
	else if (name == "ThreadedCPUSingleCore") { cs_t_ns=ns; cs_t_b=b; cs_t_a=a; }
	else if (name == "AsyncCPUSingleCore") { cs_a_ns=ns; cs_a_b=b; cs_a_a=a; }
}
END {
	if (format == "markdown") {
		print "| Profile | Faster | Speedup | Threaded ns/op | Async ns/op | Threaded B/op | Async B/op | Threaded allocs/op | Async allocs/op |";
		print "|---|---|---:|---:|---:|---:|---:|---:|---:|";
	} else {
		print "Profile            Faster    Speedup  Threaded(ns/op) Async(ns/op) Threaded(B/op) Async(B/op) Threaded(allocs) Async(allocs)";
		print "-----------------  --------  -------  --------------  ------------  --------------  -----------  ---------------  ------------";
	}
	row("IO", io_t_ns, io_a_ns, io_t_b, io_a_b, io_t_a, io_a_a);
	row("CPU-Heavy", ch_t_ns, ch_a_ns, ch_t_b, ch_a_b, ch_t_a, ch_a_a);
	row("CPU-Light", cl_t_ns, cl_a_ns, cl_t_b, cl_a_b, cl_t_a, cl_a_a);
	row("CPU-1Core", cs_t_ns, cs_a_ns, cs_t_b, cs_a_b, cs_t_a, cs_a_a);
}
function row(label, tns, ans, tb, ab, ta, aa, faster, speed) {
	if (format == "markdown") {
		if (tns == "" || ans == "") {
			printf "| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", label, "N/A", "N/A", "-", "-", "-", "-", "-", "-";
			return;
		}
		if (tns < ans) {
			faster="threaded";
			speed=ans/tns;
		} else {
			faster="async";
			speed=tns/ans;
		}
		printf "| %s | %s | %.2fx | %d | %d | %d | %d | %d | %d |\n", label, faster, speed, tns, ans, tb, ab, ta, aa;
		return;
	}
	if (tns == "" || ans == "") {
		printf "%-17s  %-8s  %-7s  %-14s  %-12s  %-14s  %-11s  %-15s  %-12s\n", label, "N/A", "N/A", "-", "-", "-", "-", "-", "-";
		return;
	}
	if (tns < ans) {
		faster="threaded";
		speed=ans/tns;
	} else {
		faster="async";
		speed=tns/ans;
	}
	printf "%-17s  %-8s  %6.2fx  %-14d  %-12d  %-14d  %-11d  %-15d  %-12d\n", label, faster, speed, tns, ans, tb, ab, ta, aa;
}
' "$tmp"
