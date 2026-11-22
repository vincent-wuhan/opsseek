# Repository 工具参数参考

由真实 Direct 注册路径生成；请勿手工修改 Schema。字段解释由 Engine 补充。
连接字段由适配器注入；以下参数不包含资源绑定、授权和运行时别名。Agent 以远端发现及实际目录为准。
结果含义、能力差异及调查步骤见上级 SKILL.md。

## repository_branches

List repository branches.

```json
{
  "additionalProperties": false,
  "properties": {},
  "type": "object"
}
```

## repository_file

Read a tracked text file at the execution-pinned revision by byte range. Follow next_offset until done=true before treating the file as fully read; a truncated range is not the whole file.

```json
{
  "additionalProperties": false,
  "properties": {
    "byte_offset": {
      "description": "Zero-based byte offset to continue reading this file; use the previous range's next_offset.",
      "minimum": 0,
      "type": "integer"
    },
    "file_path": {
      "description": "File path relative to the repository root.",
      "type": "string"
    },
    "max_bytes": {
      "description": "Maximum UTF-8 text bytes to return, up to 1 MiB.",
      "maximum": 1048576,
      "minimum": 1,
      "type": "integer"
    },
    "revision": {
      "description": "Resolved branch, tag, or commit; omit to use the execution-pinned revision.",
      "type": "string"
    }
  },
  "type": "object"
}
```

## repository_metadata

Read repository remotes and recent commits at the resolved revision.

```json
{
  "additionalProperties": false,
  "properties": {},
  "type": "object"
}
```

## repository_search

Search tracked text files at the execution-pinned revision using literal text by default or grep-style extended regular expressions when requested. Results may be paginated or truncated; use next_offset to continue until done=true and complete=true before treating the search as complete.

```json
{
  "additionalProperties": false,
  "properties": {
    "ignore_case": {
      "description": "When true, match letters case-insensitively.",
      "type": "boolean"
    },
    "page_size": {
      "description": "Maximum matches in this page, up to 100.",
      "maximum": 100,
      "minimum": 1,
      "type": "integer"
    },
    "regular_expression": {
      "description": "When true, interpret search_pattern as a grep -E extended regular expression; false uses literal text.",
      "type": "boolean"
    },
    "repository_path": {
      "description": "Optional repository-relative directory or file path to limit the search.",
      "type": "string"
    },
    "revision": {
      "description": "Resolved branch, tag, or commit; omit to use the execution-pinned revision.",
      "type": "string"
    },
    "search_pattern": {
      "description": "Text or extended regular expression to search for, such as 'foo|bar', 'func[[:space:]]+Name', or 'TODO'.",
      "type": "string"
    },
    "start_offset": {
      "description": "Zero-based match offset; use the previous page's next_offset.",
      "minimum": 0,
      "type": "integer"
    }
  },
  "type": "object"
}
```

## repository_status

Read the resolved repository revision and worktree status when applicable.

```json
{
  "additionalProperties": false,
  "properties": {},
  "type": "object"
}
```

## repository_tree

List tracked files at the execution-pinned revision, optionally under a repository-relative directory. Results are paginated; follow next_offset until done=true before treating the listing as complete.

```json
{
  "additionalProperties": false,
  "properties": {
    "page_size": {
      "description": "Maximum files in this page; defaults to 1000.",
      "maximum": 1000,
      "minimum": 1,
      "type": "integer"
    },
    "repository_path": {
      "description": "Directory path relative to the repository root; omit or use an empty string for the whole repository.",
      "type": "string"
    },
    "revision": {
      "description": "Resolved branch, tag, or commit to inspect; omit to use the execution-pinned revision.",
      "type": "string"
    },
    "start_offset": {
      "description": "Zero-based index of the first file to return; use the previous page's next_offset.",
      "minimum": 0,
      "type": "integer"
    }
  },
  "type": "object"
}
```
