"""Time crawler commands and export individual runs and summary statistics."""

import argparse
import csv
import shlex
import statistics
import subprocess
import sys
import time
from pathlib import Path


DEFAULT_CRAWLER = Path(__file__).resolve().parent.parent / "WebScraper" / "crawler"


def parse_command(value, url):
    """Split before substitution so the URL remains a single argument."""
    return [arg.replace("{url}", url) for arg in shlex.split(value)]


def measure(command, timeout):
    start = time.perf_counter()
    try:
        result = subprocess.run(
            command, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
            timeout=timeout, check=False,
        )
        status = "ok" if result.returncode == 0 else "failed"
        code = result.returncode
    except subprocess.TimeoutExpired:
        status, code = "timeout", ""
    except OSError as exc:
        print(f"Could not start {command[0]}: {exc}", file=sys.stderr)
        status, code = "start_error", ""
    return time.perf_counter() - start, status, code


def summarize(values):
    return {
        "count": len(values),
        "mean_seconds": statistics.mean(values),
        "median_seconds": statistics.median(values),
        "stdev_seconds": statistics.stdev(values) if len(values) > 1 else 0.0,
        "min_seconds": min(values),
        "max_seconds": max(values),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", default="http://localhost:8080")
    parser.add_argument("--runs", type=int, default=5)
    parser.add_argument("--timeout", type=float, default=60, help="Seconds per run")
    parser.add_argument("--output", type=Path, default=Path("benchmark_results.csv"))
    parser.add_argument("--sequential-command", help="Command with a {url} placeholder")
    parser.add_argument("--concurrent-command", help="Command with a {url} placeholder")
    args = parser.parse_args()
    if args.runs < 1 or args.timeout <= 0:
        parser.error("--runs and --timeout must be positive")

    commands = {}
    for name, value in (("sequential", args.sequential_command),
                        ("concurrent", args.concurrent_command)):
        if value is not None:
            try:
                command = parse_command(value, args.url)
            except ValueError as exc:
                parser.error(f"Invalid {name} command: {exc}")
            if not command or "{url}" not in value:
                parser.error(f"{name} command must contain {{url}}")
            commands[name] = command
        elif name == "concurrent":
            commands[name] = [str(DEFAULT_CRAWLER), "crawl", "-url", args.url]
        else:
            print("No sequential command configured; timing concurrent crawler only.")

    rows = []
    times = {name: [] for name in commands}
    for run in range(1, args.runs + 1):
        for name, command in commands.items():
            elapsed, status, code = measure(command, args.timeout)
            rows.append({"run": run, "crawler": name, "url": args.url,
                         "seconds": f"{elapsed:.6f}", "status": status, "exit_code": code})
            if status == "ok":
                times[name].append(elapsed)
            print(f"Run {run} {name}: {elapsed:.3f}s ({status})", flush=True)

    args.output.parent.mkdir(parents=True, exist_ok=True)
    with args.output.open("w", newline="", encoding="utf-8") as file:
        writer = csv.DictWriter(file, fieldnames=["run", "crawler", "url", "seconds", "status", "exit_code"])
        writer.writeheader()
        writer.writerows(rows)

    summary_path = args.output.with_name(args.output.stem + "_summary.csv")
    fields = ["crawler", "count", "mean_seconds", "median_seconds", "stdev_seconds", "min_seconds", "max_seconds"]
    with summary_path.open("w", newline="", encoding="utf-8") as file:
        writer = csv.DictWriter(file, fieldnames=fields)
        writer.writeheader()
        for name, values in times.items():
            if values:
                stats = summarize(values)
                writer.writerow({"crawler": name, **stats})
                print(f"{name}: mean {stats['mean_seconds']:.3f}s, "
                      f"median {stats['median_seconds']:.3f}s ({len(values)} successful runs)")
    print(f"Results: {args.output}\nSummary: {summary_path}")
    return 0 if all(row["status"] == "ok" for row in rows) else 1


if __name__ == "__main__":
    sys.exit(main())
