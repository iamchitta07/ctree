package tui

type treeConfig struct {
	depth         int
	excludes      []string
	includeHidden bool
	dirsOnly      bool
	showSize      bool
	gitIgnore     bool
	export        bool
	output        string
}

func initialTreeConfig() treeConfig {
	return treeConfig{
		depth:  -1,
		output: "ctree.txt",
	}
}
