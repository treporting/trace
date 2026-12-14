package model

import (
	model "github.com/treporting/trace/storage"
)

// rankingsOf is the priorities and the safety classes of the scope's
// rproject, each lowest first, as the configuration of the extractor gave
// them - see EdgedbProject.Priorities. The defaults stand where the project
// holds none: data written before 2026-12-10, and the generated data.
//
// @implements SR_52@3.1.1
func rankingsOf(filterTrace model.FilterTrace) (priorities, safeties []string, err error) {

	projects, err := model.Data.Projects()
	if err != nil {
		return nil, nil, err
	}
	var held *model.EdgedbProject
	for _, project := range projects {
		if project.Organization == filterTrace.Organization && project.Name == filterTrace.RProject {
			held = project
			break
		}
	}
	if held == nil {
		return model.DefaultPriorities, model.DefaultSafeties, nil
	}
	return model.RankingOf(held.Priorities, model.DefaultPriorities),
		model.RankingOf(held.Safeties, model.DefaultSafeties), nil
}
