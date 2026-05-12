package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	rules "test-task/internal/check_rules"
	"test-task/internal/global"
	"test-task/internal/parser"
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

	silentLong := flag.Bool("silent", false, "Print errors without exit")
	silentShort := flag.Bool("s", false, "Print errors without exit short")
	stdin := flag.Bool("stdin", false, "Read input from STDIN")

	flag.Parse()

	silent := *silentLong || *silentShort

	var (
		data []byte
		err  error
	)

	if *stdin {

		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Printf("failed to read stdin %v ", err)
			os.Exit(1)
		}

	} else {

		if flag.NArg() == 0 {
			fmt.Printf("path to the file is required %v ", err)
			if !silent {
				os.Exit(1)
			}
			return
		}

		path := flag.Arg(0)
		data, err = os.ReadFile(path)
		if err != nil {
			fmt.Printf("error reading file %v ", err)
			os.Exit(1)

		}
	}

	parsed, err := manager.Parse(data)
	if err != nil {
		fmt.Printf("error parsing file %v ", err)
		os.Exit(1)
	}

	result := glCheck.Run(parsed)
	if checkMessageConstructor(result) != "" {
		fmt.Println(checkMessageConstructor(result))
		if !silent {
			os.Exit(1)
		}
	}

}

func checkMessageConstructor(issues []rules.CheckMessage) string {
	var msg strings.Builder
	for _, i := range issues {
		msg.WriteString(string(i.Level))
		msg.WriteString(" : ")
		msg.WriteString(i.ErrorMsg)
		msg.WriteString(" : ")
		msg.WriteString(i.Tip)
		msg.WriteString("\n")
	}

	return msg.String()
}
