package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bizshuk/skills/svc/agent"
	"github.com/bizshuk/skills/svc/discover"
	"github.com/bizshuk/skills/svc/fetch"
	"github.com/bizshuk/skills/svc/tui"
	"github.com/bizshuk/skills/svc/update"
	"github.com/spf13/cobra"
)

func addCmd() *cobra.Command {
	var (
		global  bool
		project bool
		agents  []string
		depth   int
		path    string
		yes     bool
	)

	cmd := &cobra.Command{
		Use:   "add [path]",
		Short: "Discover and install skills from a source",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			defer func() {
				if err := fetch.Cleanup(); err != nil {
					fmt.Fprintf(os.Stderr, "warning: cannot remove temp folders: %v\n", err)
				}
			}()

			// Scope defaults to global unless --project is explicitly specified.
			isGlobal := true
			if project {
				isGlobal = false
			} else if cmd.Flags().Changed("global") {
				isGlobal = global
			}

			src, err := fetch.Parse(args[0])
			if err != nil {
				return fmt.Errorf("source: %w", err)
			}
			if src, err = src.WithPath(path); err != nil {
				return fmt.Errorf("path: %w", err)
			}

			cat, err := discover.Walk(ctx, fetch.New(), src, depth)
			if err != nil {
				return fmt.Errorf("discover: %w", err)
			}

			var targets []agent.Agent
			switch {
			case len(agents) > 0:
				// --agent explicitly overrides the target set, for both the
				// TUI and --yes paths.
				table := agent.Agents()
				byName := make(map[agent.AgentType]agent.Agent, len(table))
				for _, a := range table {
					byName[a.Type] = a
				}
				for _, name := range agents {
					a, ok := byName[agent.AgentType(name)]
					if !ok {
						return fmt.Errorf("unknown agent %q", name)
					}
					targets = append(targets, a)
				}
			case yes:
				// Non-interactive: install into whatever's already detected.
				targets = agent.Detect()
			default:
				// Interactive: show every known agent so the user can pick
				// freely; the TUI's agent phase pre-checks agents that are
				// detected on disk.
				targets = agent.Agents()
			}

			var sel agent.Selection
			if yes {
				for _, s := range cat.AllSkills() {
					sel.SkillPaths = append(sel.SkillPaths, s.Path)
				}
				for _, sa := range cat.AllSubagents() {
					sel.SubagentPaths = append(sel.SubagentPaths, sa.Path)
				}
				for _, a := range targets {
					sel.AgentTypes = append(sel.AgentTypes, a.Type)
				}
				sel.Global = isGlobal
			} else {
				// tui.Run drives the full skill/agent/level selection; its
				// returned Selection already reflects the user's choices at
				// every phase, so nothing further needs to be merged in.
				sel, err = tui.Run(cat, targets, isGlobal)
				if err != nil {
					return fmt.Errorf("tui: %w", err)
				}
			}

			if len(sel.SkillPaths) == 0 && len(sel.SubagentPaths) == 0 {
				return fmt.Errorf("no skills or subagents selected")
			}

			if err := agent.Apply(sel); err != nil {
				return fmt.Errorf("install: %w", err)
			}

			// Record install metadata for future "skills update".
			recordInstall(args[0], path, sel, depth)

			fmt.Fprintf(cmd.OutOrStdout(), "installed %d skill(s), %d subagent(s) into %d agent(s)\n",
				len(sel.SkillPaths), len(sel.SubagentPaths), len(sel.AgentTypes))
			return nil
		},
	}

	cmd.Flags().BoolVar(&global, "global", true, "install into user-level dirs (default)")
	cmd.Flags().BoolVar(&project, "project", false, "install into project-level dirs")
	cmd.Flags().StringSliceVar(&agents, "agent", nil, "override detected target agents")
	cmd.Flags().StringVar(&path, "path", "", "skills directory inside the source to scan (e.g. plugins/x/skills)")
	cmd.Flags().IntVar(&depth, "depth", 3, "max recursion depth")
	cmd.Flags().BoolVar(&yes, "yes", false, "skip TUI, install all detected")
	cmd.MarkFlagsMutuallyExclusive("global", "project")

	return cmd
}

// recordInstall persists the install metadata so "skills update" can
// reproduce this installation later.
func recordInstall(source, path string, sel agent.Selection, depth int) {
	f, err := update.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: cannot load installs file: %v\n", err)
		return
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: cannot resolve cwd: %v\n", err)
		return
	}

	if fetch.IsLocalPath(source) {
		if abs, err := filepath.Abs(source); err == nil {
			source = abs
		}
	}

	scope := update.ScopeProject
	if sel.Global {
		scope = update.ScopeGlobal
		cwd = "" // project path irrelevant for global installs
	}

	// Collect skill and subagent names from their paths.
	var skillNames []string
	for _, p := range sel.SkillPaths {
		skillNames = append(skillNames, agent.SkillNameFromPath(p))
	}
	var subagentNames []string
	for _, p := range sel.SubagentPaths {
		subagentNames = append(subagentNames, agent.SubagentNameFromPath(p))
	}

	var agentNames []string
	for _, t := range sel.AgentTypes {
		agentNames = append(agentNames, string(t))
	}

	update.Upsert(f, update.Entry{
		Source:      source,
		Path:        path,
		ProjectPath: cwd,
		Agents:      agentNames,
		Scope:       scope,
		Depth:       depth,
		Skills:      skillNames,
		Subagents:   subagentNames,
	})

	if err := update.Save(f); err != nil {
		fmt.Fprintf(os.Stderr, "warning: cannot save installs file: %v\n", err)
	}
}
