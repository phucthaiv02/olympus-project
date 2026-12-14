# Source this file. task_files_dir <task-dir> prints the folder that holds the files pushed to the platform
# (task.json, description.md, Dockerfile, test.patch, solution.patch): <task-dir>/submission when it exists,
# otherwise <task-dir> itself (old layout). Paths come out as C:/... on Git Bash.
# Layout: tasks/<accepted|draft|rejected>/<slug>/{submission/, version/<kind>/, README.md, CHECK-LOG.md, ...}
task_files_dir() {
  local d="${1:?task_files_dir <task-dir>}"
  [ -d "$d/submission" ] && d="$d/submission"
  (cd "$d" 2>/dev/null && { pwd -W 2>/dev/null || pwd; })
}
