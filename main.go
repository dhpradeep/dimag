package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

type Command struct {
	ID        int    `json:"id"`
	Command   string `json:"command"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

func (c Command) GetTime() time.Time {
	t, _ := time.Parse(time.RFC3339, c.Timestamp)
	if t.IsZero() {
		t, _ = time.Parse("2006-01-02T15:04:05.999999", c.Timestamp)
	}
	if t.IsZero() {
		t = time.Now()
	}
	return t
}

type Dimag struct {
	dataDir  string
	dataFile string
	commands []Command
}

func NewDimag() *Dimag {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".dimag")
	return &Dimag{
		dataDir:  dataDir,
		dataFile: filepath.Join(dataDir, "commands.json"),
		commands: []Command{},
	}
}

func (d *Dimag) ensureDataDir() error {
	return os.MkdirAll(d.dataDir, 0755)
}

func (d *Dimag) loadData() error {
	data, err := os.ReadFile(d.dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &d.commands)
}

func (d *Dimag) saveData() error {
	data, err := json.MarshalIndent(d.commands, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(d.dataFile, data, 0644)
}

func (d *Dimag) getLastCommand() string {
	homeDir, _ := os.UserHomeDir()
	shell := os.Getenv("SHELL")

	var historyFile string
	if strings.Contains(shell, "zsh") {
		historyFile = filepath.Join(homeDir, ".zsh_history")
	} else {
		historyFile = filepath.Join(homeDir, ".bash_history")
	}

	file, err := os.Open(historyFile)
	if err != nil {
		return ""
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" && !strings.HasPrefix(line, "#") {
			if strings.Contains(shell, "zsh") && strings.HasPrefix(line, ":") {
				parts := strings.SplitN(line, ";", 2)
				if len(parts) > 1 {
					lines = append(lines, parts[1])
				}
			} else {
				lines = append(lines, line)
			}
		}
	}

	if len(lines) > 1 {
		for i := len(lines) - 1; i >= 0; i-- {
			if !strings.Contains(lines[i], "dimag") {
				return lines[i]
			}
		}
	}

	return ""
}

func (d *Dimag) addCommand(message, command string) error {
	if command == "" {
		command = d.getLastCommand()
		if command == "" {
			return fmt.Errorf("could not retrieve the last command from history")
		}
	}

	newCmd := Command{
		ID:        len(d.commands) + 1,
		Command:   command,
		Message:   message,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	d.commands = append(d.commands, newCmd)
	if err := d.saveData(); err != nil {
		return err
	}

	green := color.New(color.FgGreen)
	cyan := color.New(color.FgCyan)
	white := color.New(color.FgWhite)

	green.Println("✓ Command saved successfully!")
	cyan.Print("Command: ")
	white.Println(command)
	cyan.Print("Message: ")
	white.Println(message)

	return nil
}

func (d *Dimag) listCommands() {
	if len(d.commands) == 0 {
		yellow := color.New(color.FgYellow)
		yellow.Println("No commands saved yet")
		return
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"ID", "Time", "Command", "Message"})
	table.SetBorder(true)
	table.SetRowLine(true)

	start := 0
	if len(d.commands) > 20 {
		start = len(d.commands) - 20
	}

	for i := len(d.commands) - 1; i >= start; i-- {
		cmd := d.commands[i]
		timeStr := cmd.GetTime().Format("2006-01-02 15:04")

		commandStr := cmd.Command
		if len(commandStr) > 50 {
			commandStr = commandStr[:50] + "..."
		}

		messageStr := cmd.Message
		if len(messageStr) > 30 {
			messageStr = messageStr[:30] + "..."
		}

		table.Append([]string{
			fmt.Sprintf("%d", cmd.ID),
			timeStr,
			commandStr,
			messageStr,
		})
	}

	table.Render()

	green := color.New(color.FgGreen)
	green.Printf("\nTotal commands: %d\n", len(d.commands))
}

func (d *Dimag) searchCommands(query string) {
	var results []Command
	queryLower := strings.ToLower(query)

	for _, cmd := range d.commands {
		if strings.Contains(strings.ToLower(cmd.Command), queryLower) ||
			strings.Contains(strings.ToLower(cmd.Message), queryLower) {
			results = append(results, cmd)
		}
	}

	if len(results) == 0 {
		yellow := color.New(color.FgYellow)
		yellow.Printf("No commands found matching '%s'\n", query)
		return
	}

	green := color.New(color.FgGreen)
	green.Printf("Found %d matching commands (showing last 10):\n\n", len(results))

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"ID", "Time", "Command", "Message"})
	table.SetBorder(true)
	table.SetRowLine(true)

	start := 0
	if len(results) > 10 {
		start = len(results) - 10
	}

	for i := len(results) - 1; i >= start; i-- {
		cmd := results[i]
		timeStr := cmd.GetTime().Format("2006-01-02 15:04")

		commandStr := cmd.Command
		if len(commandStr) > 50 {
			commandStr = commandStr[:50] + "..."
		}

		messageStr := cmd.Message
		if len(messageStr) > 30 {
			messageStr = messageStr[:30] + "..."
		}

		table.Append([]string{
			fmt.Sprintf("%d", cmd.ID),
			timeStr,
			commandStr,
			messageStr,
		})
	}

	table.Render()
}

func (d *Dimag) useCommand(id int, execute bool) error {
	var found *Command
	for i := range d.commands {
		if d.commands[i].ID == id {
			found = &d.commands[i]
			break
		}
	}

	if found == nil {
		return fmt.Errorf("command with ID %d not found", id)
	}

	green := color.New(color.FgGreen)
	cyan := color.New(color.FgCyan)
	white := color.New(color.FgWhite)

	cyan.Print("Command: ")
	white.Println(found.Command)
	cyan.Print("Message: ")
	white.Println(found.Message)

	if execute {
		yellow := color.New(color.FgYellow)
		yellow.Println("\nExecuting command...")

		// Determine the shell to use
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
		}

		// Execute the command
		cmd := exec.Command(shell, "-c", found.Command)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to execute command: %v", err)
		}
	} else {
		// Just print the command for copy/paste
		green.Println("\n✓ Command ready (copy and paste):")
		fmt.Println()
		fmt.Print(found.Command)
		fmt.Println()
	}

	return nil
}

func (d *Dimag) removeCommand(id int) error {
	index := -1
	for i := range d.commands {
		if d.commands[i].ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		return fmt.Errorf("command with ID %d not found", id)
	}

	removedCmd := d.commands[index]

	// Remove the command
	d.commands = append(d.commands[:index], d.commands[index+1:]...)

	// Reindex remaining commands
	for i := range d.commands {
		d.commands[i].ID = i + 1
	}

	// Save the updated data
	if err := d.saveData(); err != nil {
		return err
	}

	red := color.New(color.FgRed)
	white := color.New(color.FgWhite)

	red.Println("✗ Command removed:")
	white.Printf("  [%d] %s - %s\n", removedCmd.ID, removedCmd.Command, removedCmd.Message)

	return nil
}

func (d *Dimag) showStats() {
	if len(d.commands) == 0 {
		yellow := color.New(color.FgYellow)
		yellow.Println("No commands saved yet")
		return
	}

	commandFreq := make(map[string]int)
	for _, cmd := range d.commands {
		parts := strings.Fields(cmd.Command)
		if len(parts) > 0 {
			commandFreq[parts[0]]++
		}
	}

	type freq struct {
		command string
		count   int
	}

	var freqs []freq
	for cmd, count := range commandFreq {
		freqs = append(freqs, freq{cmd, count})
	}

	sort.Slice(freqs, func(i, j int) bool {
		return freqs[i].count > freqs[j].count
	})

	var firstDate, lastDate time.Time
	if len(d.commands) > 0 {
		firstDate = d.commands[0].GetTime()
		lastDate = d.commands[len(d.commands)-1].GetTime()
	}

	daysActive := int(lastDate.Sub(firstDate).Hours()/24) + 1
	avgPerDay := float64(len(d.commands)) / float64(daysActive)

	cyan := color.New(color.FgCyan)
	green := color.New(color.FgGreen)
	yellow := color.New(color.FgYellow)
	white := color.New(color.FgWhite)

	cyan.Println("==================================================")
	green.Println("DIMAG STATISTICS")
	cyan.Println("==================================================")
	white.Print("Total commands saved: ")
	yellow.Println(len(d.commands))
	white.Print("Days active: ")
	yellow.Println(daysActive)
	white.Print("Average commands/day: ")
	yellow.Printf("%.1f\n", avgPerDay)

	green.Println("\nTop 10 Commands:")
	cyan.Println("------------------------------")

	limit := 10
	if len(freqs) < 10 {
		limit = len(freqs)
	}

	for i := 0; i < limit; i++ {
		percentage := float64(freqs[i].count) * 100 / float64(len(d.commands))
		barLength := int(percentage / 2)
		bar := strings.Repeat("█", barLength)

		white.Printf("%2d. %-15s ", i+1, freqs[i].command)
		yellow.Printf("%4d ", freqs[i].count)
		cyan.Printf("[%-20s] %.1f%%\n", bar, percentage)
	}
}

func main() {
	dimag := NewDimag()

	if err := dimag.ensureDataDir(); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating data directory: %v\n", err)
		os.Exit(1)
	}

	if err := dimag.loadData(); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading data: %v\n", err)
		os.Exit(1)
	}

	var cmdFlag, msgFlag string

	rootCmd := &cobra.Command{
		Use:   "dimag [message]",
		Short: "Dimag - Remember your terminal commands",
		Long:  "Dimag (दिमाग) helps you save and remember important terminal commands with descriptive messages.",
		Args:  cobra.ArbitraryArgs,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		Run: func(cmd *cobra.Command, args []string) {
			if cmdFlag != "" && msgFlag != "" {
				if err := dimag.addCommand(msgFlag, cmdFlag); err != nil {
					red := color.New(color.FgRed)
					red.Printf("Error: %v\n", err)
					os.Exit(1)
				}
				return
			}

			if len(args) == 0 {
				cmd.Help()
				return
			}

			message := strings.Join(args, " ")
			if err := dimag.addCommand(message, ""); err != nil {
				red := color.New(color.FgRed)
				red.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		},
	}

	rootCmd.Flags().StringVarP(&cmdFlag, "command", "c", "", "Manually specify a command to save")
	rootCmd.Flags().StringVarP(&msgFlag, "message", "m", "", "Message when using --command")

	listCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all saved commands",
		Run: func(cmd *cobra.Command, args []string) {
			dimag.listCommands()
		},
	}

	searchCmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search for commands",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			query := strings.Join(args, " ")
			dimag.searchCommands(query)
		},
	}

	statsCmd := &cobra.Command{
		Use:   "stats",
		Short: "Show statistics",
		Run: func(cmd *cobra.Command, args []string) {
			dimag.showStats()
		},
	}

	var execFlag bool
	useCmd := &cobra.Command{
		Use:   "use [id]",
		Short: "Use a saved command by ID",
		Long:  "Retrieve a saved command by its ID. By default, prints the command for easy copy/paste. Use -e to execute directly.",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				red := color.New(color.FgRed)
				red.Printf("Error: Invalid ID '%s'\n", args[0])
				os.Exit(1)
			}

			if err := dimag.useCommand(id, execFlag); err != nil {
				red := color.New(color.FgRed)
				red.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		},
	}
	useCmd.Flags().BoolVarP(&execFlag, "exec", "e", false, "Execute the command directly")

	rmCmd := &cobra.Command{
		Use:   "rm [id]",
		Short: "Remove a saved command by ID",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				red := color.New(color.FgRed)
				red.Printf("Error: Invalid ID '%s'\n", args[0])
				os.Exit(1)
			}

			if err := dimag.removeCommand(id); err != nil {
				red := color.New(color.FgRed)
				red.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		},
	}

	rootCmd.AddCommand(listCmd, searchCmd, statsCmd, useCmd, rmCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
