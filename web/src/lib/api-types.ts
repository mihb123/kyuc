export interface Activity {
  day: string
  agent: string
  messages: number
  sessions: number
}

export interface Commit {
  hash: string
  parents: string[]
  at: number
  author: string
  refs?: string
  subject: string
  files: number
  added: number
  deleted: number
}

export interface CommitPage {
  items: Commit[]
  total: number
}

export interface Decision {
  UID: string
  Host: string
  Root: string
  Project: string
  Title: string
  Choice: string
  Why: string
  Rejected: string
  Session: string
  N: number
  ReplacedBy: string
  CreatedAt: number
  UpdatedAt: number
}

export interface Edit {
  Path: string
  Added: string
}

export interface Me {
  local: boolean
  signed_in: boolean
  central: string
  name: string
  owner: string
  token: string
  guest: string
  allowed: boolean
}

export interface Message {
  ID: number
  Key: string
  N: number
  Role: string
  Text: string
  Tool: string
  Input: string
  Output: string
  Failed: boolean
  TS: number
  DoneTS: number
  Edits: Edit[]
}

export interface Overview {
  summary: Summary
  activity: Activity[]
  days: number
}

export interface Patch {
  patch: string
}

export interface ProjectItem {
  uid: string
  name: string
  paths: string[]
  sessions: number
  last_at: number
}

export interface RangeCommit {
  hash: string
  at: number
  author: string
  subject: string
  ref?: string
  guess?: boolean
}

export interface RangeFile {
  path: string
  added: string
  deleted: string
}

export interface RangeSession {
  session: Session
  from: number
  to: number
  first_at: number
  last_at: number
  other_children?: number
  files?: string[]
  messages: Message[]
}

export interface RangeView {
  repo: string
  from: string
  to: string
  start: number
  end: number
  stat: string
  commits: RangeCommit[]
  files: RangeFile[]
  decisions?: Decision[]
  sessions: RangeSession[]
  patch?: string
}

export interface Result {
  ref: string
  project: string
  agent?: string
  role: string
  title?: string
  at: number
  snippet: string
  decision?: string
  replaced_by?: string
  commit?: string
}

export interface SearchPage {
  results: Result[]
  note: string
}

export interface Session {
  ID: number
  UID: string
  Agent: string
  Host: string
  Root: string
  Cwd: string
  Title: string
  Model: string
  Branch: string
  Child: boolean
  ParentUID: string
  ParentKey: string
  StartedAt: number
  UpdatedAt: number
  Project: string
  Messages: number
  Archived: boolean
}

export interface SessionPage {
  items: Session[]
  total: number
}

export interface Summary {
  sessions: number
  children: number
  messages: number
  requests: number
  files: number
  decisions: number
  since: number
}

export interface Token {
  id: string
  name: string
  kind: string
  owner: string
  created_at: number
  used_at: number
  expires_at: number
}

export interface View {
  Session: Session
  Parent: string
  Children: Session[]
  Messages: Message[]
  Files?: string[]
  Decisions?: Decision[]
}

export interface Api {
  commits: CommitPage
  decisions: Decision[]
  diff: Patch
  overview: Overview
  projects: ProjectItem[]
  range: RangeView
  search: SearchPage
  session: View
  sessions: SessionPage
}
