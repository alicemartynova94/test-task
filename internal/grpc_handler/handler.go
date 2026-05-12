package grpc_handler

import (
	"context"
	rules "test-task/internal/check_rules"
	"test-task/internal/global"
	"test-task/internal/parser"
	"test-task/pkg/api"
)

type Handler struct {
	api.UnimplementedConfigAnalysisServiceServer
	Manager parser.ParsersManager
	Checker global.GlobalCheck
}

func (h *Handler) AnalyzeConfigData(ctx context.Context, req *api.AnalyzeConfigFileRequest) (*api.AnalyzeConfigFileResponse, error) {
	data := req.Content

	parsed, err := h.Manager.Parse(data)
	if err != nil {
		return nil, err
	}

	issues := h.Checker.Run(parsed)
	response := responseConstructor(issues)

	return &api.AnalyzeConfigFileResponse{Issues: response}, nil
}

func responseConstructor(issues []rules.CheckMessage) []*api.Issue {
	response := make([]*api.Issue, 0, len(issues))

	for _, issue := range issues {
		response = append(response, &api.Issue{
			Level: string(issue.Level),
			Error: issue.ErrorMsg,
			Tip:   issue.Tip,
		})
	}

	return response
}
