// Package todo is the TODO service: workspaces, tasks, collaboration, history,
// reminders, notifications and views.
//
// Layers (ARC-6): transport → endpoint → service → repository. It never imports
// the Auth service; shared formats live in the contracts module (ARC-5).
package todo
