package main

import (
	"fmt"
	"io"
	"os/exec"
)

func main() {
	// Create commands
	tree := exec.Command("tree")
	sort := exec.Command("sort")

	// Set up the pipe
	stdout, _ := tree.StdoutPipe()
	sort.Stdin = stdout

	// Start the first command
	_ = tree.Start()

	// Execute the second command and get output
	output, _ := sort.Output()

	// Print the result
	fmt.Print(string(output))

	// Wait for tree to finish
	_ = tree.Wait()
}