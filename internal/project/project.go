package project

type Project struct {
	ID     string
	Name   string
	Active bool
}

func ProjectNameLookup(projects []Project) func(string) (string, bool) {
	projectNames := make(map[string]string, len(projects))
	for _, project := range projects {
		projectNames[project.ID] = project.Name
	}

	return func(projectID string) (string, bool) {
		name, ok := projectNames[projectID]
		return name, ok
	}
}
