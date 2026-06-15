package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino/adk"

	"eino-parent-child-demo/internal/agents"
	"eino-parent-child-demo/internal/config"
	"eino-parent-child-demo/internal/model"
)

func main() {
	var query string
	flag.StringVar(&query, "q", "", "single question to ask")
	flag.Parse()

	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	chatModel, err := model.NewChatModel(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	agent, err := agents.NewParentChildAgent(ctx, chatModel)
	if err != nil {
		log.Fatal(err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: true,
	})

	if strings.TrimSpace(query) != "" {
		runOnce(ctx, runner, query)
		return
	}

	runREPL(ctx, runner)
}

func runREPL(ctx context.Context, runner *adk.Runner) {
	fmt.Println("Eino 主子 Agent 示例已启动。输入 /exit 退出。")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n> ")
		if !scanner.Scan() {
			fmt.Println()
			return
		}

		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}

		if text == "/exit" {
			return
		}

		runOnce(ctx, runner, text)
	}
}

func runOnce(ctx context.Context, runner *adk.Runner, query string) {
	iter := runner.Query(ctx, query)
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}

		if event.Err != nil {
			log.Printf("agent error: %v", event.Err)
			continue
		}

		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		output := event.Output.MessageOutput
		if output.IsStreaming && output.MessageStream != nil {
			for {
				chunk, err := output.MessageStream.Recv()
				if err == io.EOF {
					fmt.Println()
					break
				}
				if err != nil {
					log.Printf("stream recv error: %v", err)
					break
				}

				if chunk == nil || strings.TrimSpace(chunk.Content) == "" {
					continue
				}
				fmt.Print(chunk.Content)
			}
			continue
		}

		msg, err := output.GetMessage()
		if err != nil {
			log.Printf("read message error: %v", err)
			continue
		}
		if msg == nil || strings.TrimSpace(msg.Content) == "" {
			continue
		}

		fmt.Println(msg.Content)
	}
}
