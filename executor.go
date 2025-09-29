package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Функция ExecuteCommand разбирает и выполняет одну строку команды, обрабатывая конвейеры,
// условное выполнение, подстановку переменных окружения и перенаправление ввода/вывода.
func ExecuteCommand(input string) {
	// Обрабатываем условное выполнение (&& и ||)
	commands := splitKeepDelimiters(input, "&&", "||")

	success := true
	for _, command := range commands {
		cmdPart := strings.TrimSpace(command)
		if cmdPart == "" {
			continue
		}

		// Обрабатываем конвейеры внутри каждого условного блока
		pipelineCommands := strings.Split(cmdPart, "|")
		var prevStdout io.ReadCloser
		var cmds []*exec.Cmd

		if strings.HasPrefix(cmdPart, "&&") {
			if !success {
				continue // Skip if previous command failed
			}
		} else if strings.HasPrefix(cmdPart, "||") {
			if success {
				continue // Skip if previous command succeeded
			}
		}

		success, cmds = runBuildInOrMakeCmds(pipelineCommands, prevStdout, cmds)

		// Execute pipeline if there are commands
		if len(cmds) > 0 {
			for _, cmd := range cmds {
				err := cmd.Start()
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error starting command:", err)
					success = false
					break
				}
			}

			for _, cmd := range cmds {
				err := cmd.Wait()
				if err != nil {
					fmt.Fprintln(os.Stderr, "Command finished with error:", err)
					success = false
				} else {
					success = true
				}
			}
		}
	}
}

func runBuildInOrMakeCmds(pipelineCommands []string, prevStdout io.ReadCloser, cmds []*exec.Cmd) (bool, []*exec.Cmd) {
	var success = true
	for i, cmdStr := range pipelineCommands {
		cmdStr = strings.TrimSpace(cmdStr)
		cmdStr = strings.TrimPrefix(cmdStr, "||")
		cmdStr = strings.TrimPrefix(cmdStr, "&&")

		if cmdStr == "" {
			continue
		}

		// Подстановка переменных окружения
		cmdStr = os.ExpandEnv(cmdStr)

		// Перенаправление ввода/вывода
		var inputFile, outputFile string
		parts := strings.Fields(cmdStr)
		inputFile, outputFile, args := pipelineArgs(parts, inputFile, outputFile)

		if len(args) == 0 {
			continue
		}

		cmdName := args[0]
		cmdArgs := args[1:]

		isBuiltin := true
		var builtinErr error
		var builtinOutput string

		switch cmdName {
		case "cd":
			if len(cmdArgs) == 0 {
				builtinErr = fmt.Errorf("cd: missing argument")
			} else {
				builtinErr = os.Chdir(cmdArgs[0])
			}
		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				builtinErr = err
			} else {
				builtinOutput = dir + "\n"
			}
		case "echo":
			builtinOutput = strings.Join(cmdArgs, " ") + "\n"
		case "kill":
			if len(cmdArgs) == 0 {
				builtinErr = fmt.Errorf("kill: missing PID")
			} else {
				pid := 0
				_, err := fmt.Sscanf(cmdArgs[0], "%d", &pid)
				if err != nil {
					builtinErr = fmt.Errorf("kill: invalid PID: %w", err)
				} else {
					process, err := os.FindProcess(pid)
					if err != nil {
						builtinErr = fmt.Errorf("kill: process not found: %w", err)
					} else {
						builtinErr = process.Signal(syscall.SIGTERM)
					}
				}
			}
		case "ps":
			var cmd *exec.Cmd
			if os.Getenv("GOOS") == "windows" {
				cmd = exec.Command("tasklist")
			} else {
				cmd = exec.Command("ps", "aux")
			}
			var out bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = os.Stderr
			err := cmd.Run()
			if err != nil {
				builtinErr = err
			} else {
				builtinOutput = out.String()
			}
		case "true":
			success = true
		case "false":
			success = false
		default:
			isBuiltin = false
		}

		if isBuiltin {
			if builtinErr != nil {
				fmt.Fprintln(os.Stderr, builtinErr)
				success = false
				break
			} else {
				if builtinOutput != "" {
					if i < len(pipelineCommands)-1 {
						// Если не последняя команда, пишем в конвейер
						r, w := io.Pipe()
						go func() {
							defer w.Close()
							builtinOutput = strings.TrimSuffix(builtinOutput, "\n")
							fmt.Fprint(w, builtinOutput)
						}()
						prevStdout = r
					} else {
						// Если последняя команда, пишем в os.Stdout
						if outputFile != "" {
							f, err := os.Create(outputFile)
							if err != nil {
								fmt.Fprintln(os.Stderr, "Error creating output file:", err)
								success = false
								break
							}
							os.Stdout = f
						}
						if prevStdout != nil {
							_, err := io.Copy(os.Stdout, prevStdout)
							if err != nil {
								fmt.Fprintln(os.Stderr, "Error reading from pipe:", err)
								success = false
								break
							}
						}

						fmt.Fprint(os.Stdout, builtinOutput)
					}
				}
			}

			if len(pipelineCommands) == 1 || (len(pipelineCommands) > 1 && builtinOutput != "") {
				continue
			}
		}

		// Внешние команды
		cmd := exec.Command(cmdName, cmdArgs...)
		cmds = append(cmds, cmd)

		if prevStdout != nil {
			cmd.Stdin = prevStdout
		}

		if inputFile != "" {
			f, err := os.Open(inputFile)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error opening input file:", err)
				success = false
				break
			}
			cmd.Stdin = f
		}

		if i < len(pipelineCommands)-1 { // Если не последняя в конвейере
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error creating stdout pipe:", err)
				success = false
				break
			}
			prevStdout = stdout
		} else {
			if outputFile != "" {
				f, err := os.Create(outputFile)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error creating output file:", err)
					success = false
					break
				}
				if prevStdout != nil {
					_, err = io.Copy(os.Stdout, prevStdout)
					if err != nil {
						fmt.Fprintln(os.Stderr, "Error reading from pipe:", err)
						success = false
						break
					}
				}
				cmd.Stdout = f
			} else {
				cmd.Stdout = os.Stdout
			}
		}
		cmd.Stderr = os.Stderr
	}
	return success, cmds
}

func pipelineArgs(parts []string, inputFile string, outputFile string) (string, string, []string) {
	processedParts := []string{}
	for j := 0; j < len(parts); j++ {
		if parts[j] == "<" && j+1 < len(parts) {
			inputFile = parts[j+1]
			j++
		} else if parts[j] == ">" && j+1 < len(parts) {
			outputFile = parts[j+1]
			j++
		} else {
			processedParts = append(processedParts, parts[j])
		}
	}
	args := processedParts
	return inputFile, outputFile, args
}
