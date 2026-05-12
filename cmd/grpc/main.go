package main

import (
	"google.golang.org/grpc"
	"log"
	"net"
	rules "test-task/internal/check_rules"
	"test-task/internal/global"
	"test-task/internal/grpc_handler"
	"test-task/internal/parser"
	"test-task/pkg/api"
)

func main() {
	manager := parser.ParsersManager{Parsers: []parser.Parser{
		parser.JSONParser{},
		parser.YAMLParser{},
	},
	}

	glCheck := global.GlobalCheck{Rules: []rules.Rule{
		rules.LoggingRule{},
		rules.PasswordRule{},
		rules.AlgorithmRule{},
		rules.HostRule{},
		rules.TLSRule{},
	},
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	api.RegisterConfigAnalysisServiceServer(grpcServer, &grpc_handler.Handler{
		Manager: manager,
		Checker: glCheck,
	})

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
