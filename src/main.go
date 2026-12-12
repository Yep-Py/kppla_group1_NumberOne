package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Run myITS-v2: %v\n", err)
		os.Exit(1)
	}
}

func run(input io.Reader, output io.Writer) error {
	accounts, err := data.LoadAccounts()
	if err != nil {
		return err
	}
	courses, err := data.LoadCourses()
	if err != nil {
		return err
	}
	enrollments, err := data.LoadEnrollments()
	if err != nil {
		return err
	}
	attendance, err := data.LoadAttendance()
	if err != nil {
		return err
	}
	grades, err := data.LoadGrades()
	if err != nil {
		return err
	}

	fmt.Fprintln(output, "myITS-v2")
	scanner := bufio.NewScanner(input)
	var session Session
	term := os.Getenv("TERM")
	clearScreen := term != "" && term != "dumb" && isTerminal(input) && isTerminal(output)
	const prompt = "myits> "
	const clearDisplay = "\x1b[2J\x1b[3J\x1b[H" // Clear the screen and scrollback, then move the cursor home.

	for {
		fmt.Fprint(output, prompt)
		if !scanner.Scan() {
			return scanner.Err()
		}

		command := strings.TrimSpace(scanner.Text())
		args := strings.Fields(command)
		if len(args) == 0 {
			continue
		}
		if clearScreen {
			displayCommand := strings.Map(func(r rune) rune {
				if unicode.IsControl(r) {
					return ' '
				}
				return r
			}, command)
			fmt.Fprintln(output, clearDisplay+prompt+displayCommand)
		}

		switch command {
		case "help":
			printMenu(output, session.Account)
		case "exit":
			fmt.Fprintln(output, "Goodbye.")
			return nil
		case "logout":
			session.logout(output)
		default:
			switch args[0] {
			case "login":
				if !session.login(scanner, output, accounts, args[1:]) {
					return scanner.Err()
				}
			case "frs":
				if session.requireRole(output, data.Student) {
					switch {
					case len(args) == 2 && args[1] == "catalog":
						handleCatalog(output, courses, session.SectionOverrides)
					case len(args) >= 2 && args[1] == "select":
						session.selectCourses(output, courses, args[2:])
					case len(args) == 2 && args[1] == "plan":
						session.planCourses(output, courses)
					case len(args) > 2 && args[1] == "plan":
						fmt.Fprintln(output, "Usage: frs plan")
					case len(args) >= 2 && args[1] == "close":
						session.closeSection(output, courses, args[2:])
					case len(args) >= 2 && args[1] == "reopen":
						session.reopenSection(output, courses, args[2:])
					case len(args) >= 2 && args[1] == "export":
						if fileExportAvailable() {
							session.exportDraft(output, courses, args[2:])
						} else {
							fmt.Fprintln(output, "FRS export is available only in the local CLI.")
						}
					default:
						usage := "Usage: frs catalog | frs select <code...> | frs plan | frs close <section> | frs reopen <section>"
						if fileExportAvailable() {
							usage += " | " + exportCommand
						}
						fmt.Fprintln(output, usage)
					}
				}
			case "home":
				if !session.requireRole(output, data.Student) {
					continue
				}
				if len(args) != 1 {
					fmt.Fprintln(output, "Usage: home")
					continue
				}
				account := session.Account
				fmt.Fprintf(output, "%s (%s) - %s, Semester %d\n", account.Name, account.ID, account.Program, account.Semester)
				printMenu(output, account)
			case "schedule", "grades", "attendance":
				if !session.requireRole(output, data.Student) {
					continue
				}
				username := session.Account.Username
				switch args[0] {
				case "schedule":
					session.showSchedule(output, args[1:], courses, enrollments[username])
				case "grades":
					showGrades(output, args[1:], courses, grades[username], session.Account.Semester)
				case "attendance":
					if len(args) != 1 {
						fmt.Fprintln(output, "Usage: attendance")
						continue
					}
					showAttendance(output, courses, enrollments[username], attendance[username])
				}
			case "classroom":
				if !session.openClassroom(scanner, output, args[1:]) {
					return scanner.Err()
				}
			default:
				fmt.Fprintf(output, "Unknown command %q. Type help for available commands.\n", command)
			}
		}
	}
}

func isTerminal(stream any) bool {
	file, ok := stream.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func printMenu(output io.Writer, account *data.Account) {
	if account == nil {
		fmt.Fprintln(output, "  help - Show available commands")
		fmt.Fprintln(output, "  login <demo-user> - Sign in to a demo account")
		fmt.Fprintln(output, "  exit - Close myITS-v2")
		return
	}

	switch account.Role {
	case data.Student:
		fmt.Fprintln(output, "Student menu")
		fmt.Fprintln(output, "  home - View the student profile")
		fmt.Fprintln(output, "  frs select <code...> - Replace the course selection")
		fmt.Fprintln(output, "  frs plan - Generate a conflict-free FRS draft")
		fmt.Fprintln(output, "  frs catalog - Browse the class catalog")
		fmt.Fprintln(output, "  frs close <section> - Simulate a full class section")
		fmt.Fprintln(output, "  frs reopen <section> - Reopen a simulated section")
		if fileExportAvailable() {
			fmt.Fprintln(output, "  "+exportCommand+" - Export the current FRS draft")
		}
		fmt.Fprintln(output, "  schedule [draft] - View the enrolled timetable or FRS draft")
		fmt.Fprintln(output, "  grades [semester|all] - View grades and transcript")
		fmt.Fprintln(output, "  attendance - View course attendance")
		fmt.Fprintln(output, "  classroom - View course assignments")
	case data.Lecturer:
		fmt.Fprintln(output, "Lecturer menu")
		fmt.Fprintln(output, "  classroom - View taught courses and publish assignments")
	}
	fmt.Fprintln(output, "  help - Show available commands")
	fmt.Fprintln(output, "  logout - Sign out")
	fmt.Fprintln(output, "  exit - Close myITS-v2")
}
