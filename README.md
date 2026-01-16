# tali

`tali` is a small CLI tool for **live frequency tallies** on a stream of lines.

Think:

```
any | sort | uniq -c
```

…but **updated live** as stdin comes in.

[![asciicast](https://asciinema.org/a/nUKXYFPy6R5peHjsxmXMdnv2k.svg)](https://asciinema.org/a/nUKXYFPy6R5peHjsxmXMdnv2k)

---

## Installation

```bash
go install github.com/zcag/tali@latest
```

Make sure `$GOPATH/bin` (or `$GOBIN`) is in your `PATH`.

---

## Features
- **Live tally** of stdin lines with real-time updates (every 100ms)
- **Automatic terminal adaptation** - fits display to your terminal height
- **Smart display** - shows only what fits on screen
- **Overflow aggregation** - hidden entries grouped as `<others>`
- **Clean final output** - when stream stops (EOF / Ctrl-C), prints full sorted tally
- **No configuration needed** - works out of the box

---

## Quick Start

Basic usage - count any repeating lines:

```bash
echo -e "apple\nbanana\napple\napple\nbanana" | tali
```

**Output:**
```
      1 banana
      3 apple
```

---

## Real-World Examples

### 1. Monitor Network Connections

Count outbound connections by IP address in real-time:

```bash
ss -tun \
  | awk 'NR>1 {print $5}' \
  | sed 's/:.*//' \
  | tali
```

**Live output** (updates continuously):
```
      2 192.168.1.100
      4 10.0.0.50
     12 8.8.8.8
     <others> (5 items, 18 total)
```

**Final output** (after Ctrl-C):
```
      1 172.217.14.206
      1 142.250.80.46
      2 192.168.1.100
      2 151.101.1.140
      3 104.16.132.229
      4 10.0.0.50
     12 8.8.8.8
     18 cloudflare.com
```

### 2. Analyze File Types in a Directory

Count file extensions across your filesystem:

```bash
find ~ -type f -name '*.*' 2>/dev/null \
  | sed 's/.*\.//' \
  | tr A-Z a-z \
  | tali
```

**Sample output:**
```
      8 md
     23 json
     45 yml
    127 txt
    856 log
   2341 js
   <others> (34 items, 1849 total)
```

### 3. Analyze Web Server Logs

Count HTTP status codes from access logs:

```bash
tail -f /var/log/nginx/access.log \
  | awk '{print $9}' \
  | tali
```

**Live output:**
```
      3 301
      7 404
    142 200
```

### 4. Monitor Git Commit Activity

See who's committing to your repository:

```bash
git log --pretty=format:'%an' | tali
```

**Output:**
```
      5 Bob Smith
     12 Alice Johnson
     34 John Doe
```

### 5. Process Log Levels

Tally log severity levels in real-time:

```bash
tail -f application.log \
  | grep -oE '(DEBUG|INFO|WARN|ERROR)' \
  | tali
```

**Live output:**
```
      2 ERROR
      8 WARN
     45 INFO
    203 DEBUG
```

### 6. Count Command Usage from Shell History

```bash
history | awk '{print $2}' | tali
```

**Output:**
```
     12 cd
     18 vim
     23 git
     45 ls
    134 grep
```

### 7. Monitor Docker Container Restarts

```bash
docker events --filter 'event=restart' \
  | awk '{print $4}' \
  | tali
```

### 8. Analyze HTTP Methods from API Logs

```bash
tail -f api.log \
  | grep -oE '(GET|POST|PUT|DELETE|PATCH)' \
  | tali
```

**Output:**
```
      3 DELETE
      8 PATCH
     23 PUT
     67 POST
    234 GET
```

---

## Output Behavior

### Live View
- Updates every 100ms
- **Sorted by count** (ascending): small counts at top, large counts at bottom
- **Adapts to terminal height** automatically
- **Overflow handling**: entries that don't fit are aggregated as `<others>`
  ```
        1 rare_item
        3 uncommon_item
       12 frequent_item
     <others> (47 items, 328 total)
  ```

### Final Output (on EOF or Ctrl-C)
- Complete list of all tallied items
- Same sorting (count ascending)
- No `<others>` aggregation
- **Pipe-friendly**: suitable for further processing or saving
  ```bash
  cat data.txt | tali > results.txt
  cat data.txt | tali | grep -v "^[ ]*[0-9] "  # items with 10+ occurrences
  ```

---

## Use Cases

- **System monitoring**: Track connections, processes, errors in real-time
- **Log analysis**: Aggregate log levels, status codes, error messages
- **Data exploration**: Quick frequency analysis of any text stream
- **Development**: Monitor test results, build outputs, API calls
- **DevOps**: Watch deployment events, container statuses, metrics

---

## Advanced Usage

### Combining with Other Tools

**Find most common words in a file:**
```bash
cat book.txt \
  | tr '[:space:]' '\n' \
  | tr '[:upper:]' '[:lower:]' \
  | grep -v '^$' \
  | tali
```

**Monitor failed SSH attempts:**
```bash
tail -f /var/log/auth.log \
  | grep 'Failed password' \
  | awk '{print $11}' \
  | tali
```

**Track Kubernetes pod states:**
```bash
watch -n 1 'kubectl get pods --all-namespaces' \
  | awk 'NR>1 {print $4}' \
  | tali
```

---

## Tips

- Press **Ctrl-C** to stop the stream and see the complete tally
- Works great with `tail -f` for monitoring live log files
- Combine with `watch` for periodic sampling
- Pipe the final output to `sort -rn` for descending order
- Use with `head` or `tail` to limit final output:
  ```bash
  cat data.txt | tali | tail -10  # top 10 most frequent
  ```

---

## Todo
* Detect non-TTY output and skip live redraw
* Sort options (ascending/descending, by key/value)
* Variable sample frequency
* Limit unique keys to keep
* Custom output formatting
* JSON output mode
