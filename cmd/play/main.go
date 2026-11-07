// Command play runs a detective case as a game in the terminal.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/Zmey56/hallucination-detective/cases"
	"github.com/Zmey56/hallucination-detective/detective"
)

func main() {
	caseName := flag.String("case", "lost-shell.json", "embedded case file to play")
	flag.Parse()
	if err := run(os.Stdin, os.Stdout, *caseName); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer, caseName string) error {
	c, err := detective.Load(cases.FS, caseName)
	if err != nil {
		return err
	}
	g := &game{c: c, in: bufio.NewScanner(in), out: out}

	fmt.Fprintf(out, "%s\n\n%s\n", c.Title, c.Intro)
	g.printClues()

	score := 0
	for i := range c.Claims {
		points, ok := g.playClaim(&c.Claims[i])
		if !ok {
			return g.in.Err() // EOF: stop quietly
		}
		score += points
	}

	fmt.Fprintf(out, "\nCase closed. Score: %d of %d.\n", score, 2*len(c.Claims))
	fmt.Fprintln(out, "Remember: a confident answer is not the same as a correct one.")
	return nil
}

type game struct {
	c   *detective.Case
	in  *bufio.Scanner
	out io.Writer
}

// ask prints a prompt and reads one line. It returns false on EOF.
func (g *game) ask(prompt string) (string, bool) {
	fmt.Fprint(g.out, prompt)
	if !g.in.Scan() {
		fmt.Fprintln(g.out)
		return "", false
	}
	return strings.TrimSpace(g.in.Text()), true
}

func (g *game) printClues() {
	fmt.Fprintln(g.out, "\nClues:")
	for i, cl := range g.c.Clues {
		fmt.Fprintf(g.out, "  %d. %s: %s\n", i+1, cl.Title, cl.Text)
	}
}

// playClaim loops until the claim is solved. Wrong answers cost nothing.
func (g *game) playClaim(claim *detective.Claim) (int, bool) {
	fmt.Fprintf(g.out, "\nSWARM says: %q   [confidence: %d%%]\n", claim.AISays, claim.Confidence)
	hintsShown := 0
	for {
		fmt.Fprintln(g.out, "\n[1] Correct   [2] Mistake   [3] Need to check   [h] Hint   [c] Show clues")
		choice, ok := g.ask("> ")
		if !ok {
			return 0, false
		}

		var v detective.Verdict
		switch strings.ToLower(choice) {
		case "1":
			v = detective.Correct
		case "2":
			v = detective.Mistake
		case "3":
			v = detective.NeedToCheck
		case "h":
			if hintsShown == len(claim.Hints) {
				fmt.Fprintln(g.out, "No more hints for this claim.")
			} else {
				fmt.Fprintln(g.out, "Hint:", claim.Hints[hintsShown])
				hintsShown++
			}
			continue
		case "c":
			g.printClues()
			continue
		default:
			fmt.Fprintln(g.out, "Please type 1, 2, 3, h or c.")
			continue
		}

		evidence := ""
		if v != detective.NeedToCheck {
			if evidence, ok = g.askClue(); !ok {
				return 0, false
			}
		}

		res, err := detective.Judge(g.c, claim.ID, v, evidence)
		if err != nil {
			fmt.Fprintln(g.out, "Something went wrong:", err)
			continue
		}
		fmt.Fprintln(g.out, res.Feedback)
		if res.Result == detective.Solved {
			fmt.Fprintln(g.out, "Why:", res.Explain)
			return res.Points, true
		}
	}
}

// askClue asks for a clue number until it gets a valid one.
func (g *game) askClue() (string, bool) {
	for {
		line, ok := g.ask("Which clue proves it? Enter a clue number: ")
		if !ok {
			return "", false
		}
		n, err := strconv.Atoi(line)
		if err == nil && n >= 1 && n <= len(g.c.Clues) {
			return g.c.Clues[n-1].ID, true
		}
		fmt.Fprintf(g.out, "Please type a number from 1 to %d.\n", len(g.c.Clues))
	}
}
