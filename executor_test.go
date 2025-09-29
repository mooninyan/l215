package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestExecuteCommandBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"echo command", "echo hello world", "hello world\n"},
		{"pwd command", "pwd", ""},
		{"cd command", "cd ..", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			ExecuteCommand(tt.input)

			w.Close()
			out, _ := io.ReadAll(r)
			r.Close()
			os.Stdout = oldStdout
			output := string(out)

			if tt.name == "pwd command" {
				dir, _ := os.Getwd()
				tt.expected = dir + "\n"
			}

			if tt.name == "cd command" {
				if output != "" {
					t.Errorf("cd command produced unexpected output: %s", output)
				}
			} else if output != tt.expected {
				t.Errorf("For input '%s', expected '%s', got '%s'", tt.input, tt.expected, output)
			}
		})
	}
}

func TestExecuteCommandPipelines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"echo | echo", "echo hello | echo", "hello\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			ExecuteCommand(tt.input)

			w.Close()
			out, _ := io.ReadAll(r)
			r.Close()
			os.Stdout = oldStdout
			output := string(out)

			if output != tt.expected {
				t.Errorf("For input '%s', expected '%s', got '%s'", tt.input, tt.expected, output)
			}
		})
	}
}

func TestExecuteCommandConditional(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"true && echo success", "true && echo success", "success\n"},
		{"false && echo fail", "false && echo fail", ""},
		{"true || echo fail", "true || echo fail", ""}, // Corrected expected output
		{"false || echo success", "false || echo success", "success\n"},
		{"echo 1 && echo 2 || echo 3", "echo 1 && echo 2 || echo 3", "1\n2\n"}, // Corrected input
		{"false && echo 1 || echo 2", "false && echo 1 || echo 2", "2\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			ExecuteCommand(tt.input)

			w.Close()
			out, _ := io.ReadAll(r)
			r.Close()
			os.Stdout = oldStdout
			output := string(out)

			if output != tt.expected {
				t.Errorf("For input '%s', expected '%s', got '%s'", tt.input, tt.expected, output)
			}
		})
	}
}

func TestExecuteCommandRedirection(t *testing.T) {
	tempInputFile := "test_input.txt"
	tempOutputFile := "test_output.txt"

	defer os.Remove(tempInputFile)
	defer os.Remove(tempOutputFile)

	err := os.WriteFile(tempInputFile, []byte("redirected input\n"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test input file: %v", err)
	}

	tests := []struct {
		name     string
		input    string
		expected string // Expected content of output file or stdout
	}{
		{"echo to file", "echo hello > " + tempOutputFile, "hello\n"},
		// Removed "echo from file" as echo does not read from stdin
		// Removed "cat" tests as they rely on external commands not guaranteed to be present
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			os.WriteFile(tempOutputFile, []byte(""), 0644) // Clear output file

			ExecuteCommand(tt.input)

			w.Close()
			out, _ := io.ReadAll(r)
			r.Close()
			os.Stdout = oldStdout
			stdoutOutput := string(out)

			if strings.Contains(tt.name, "to file") {
				content, err := os.ReadFile(tempOutputFile)
				if err != nil {
					t.Errorf("Failed to read output file '%s': %v", tempOutputFile, err)
				}
				if string(content) != tt.expected {
					t.Errorf("For input '%s', expected file content '%s', got '%s'", tt.input, tt.expected, string(content))
				}
			} else {
				if stdoutOutput != tt.expected {
					t.Errorf("For input '%s', expected stdout '%s', got '%s'", tt.input, tt.expected, stdoutOutput)
				}
			}
		})
	}
}

func TestExecuteGoVersionRedirection(t *testing.T) {
	tempOutputFile := "test_output.txt"
	defer os.Remove(tempOutputFile)

	tests := []struct {
		name     string
		input    string
		expected string // Expected content of output file or stdout
	}{
		{"go version to file", "go version > " + tempOutputFile, "go version"},
		// Removed "echo from file" as echo does not read from stdin
		// Removed "cat" tests as they rely on external commands not guaranteed to be present
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.WriteFile(tempOutputFile, []byte(""), 0644) // Clear output file

			ExecuteCommand(tt.input)

			content, err := os.ReadFile(tempOutputFile)
			if err != nil {
				t.Errorf("Failed to read output file '%s': %v", tempOutputFile, err)
			}
			if !strings.Contains(string(content), "go version") {
				t.Errorf("For input '%s', expected file content '%s', got '%s'", tt.input, tt.expected, string(content))
			}
		})
	}
}

func TestExecuteCommandEnvVarSubstitution(t *testing.T) {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	os.Setenv("TEST_VAR", "env_value")
	defer os.Unsetenv("TEST_VAR")

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"echo with env var", "echo $TEST_VAR", "env_value\n"},
		{"echo with unset env var", "echo $UNSET_VAR", "\n"},
		{"echo with mixed text and env var", "echo hello $TEST_VAR world", "hello env_value world\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset stdout for each test iteration
			w.Close()
			r, w, _ = os.Pipe()
			os.Stdout = w

			ExecuteCommand(tt.input)

			w.Close()
			out, _ := io.ReadAll(r)
			r.Close()
			os.Stdout = oldStdout // Restore stdout
			output := string(out)

			if output != tt.expected {
				t.Errorf("For input '%s', expected '%s', got '%s'", tt.input, tt.expected, output)
			}
		})
	}
}
