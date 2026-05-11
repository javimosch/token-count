package main
import ("bufio";"fmt";"os";"strings")
func main() {
	text := ""
	if len(os.Args) > 1 {
		text = strings.Join(os.Args[1:], " ")
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		lines := []string{}
		for scanner.Scan() { lines = append(lines, scanner.Text()) }
		text = strings.Join(lines, "\n")
	}
	chars := len(text)
	words := len(strings.Fields(text))
	lines := len(strings.Split(text, "\n"))
	// Simple token estimate: split on whitespace and punctuation
	tokens := 0
	inWord := false
	for _, r := range text {
		if r == ' ' || r == '\n' || r == '\t' {
			inWord = false
		} else if !inWord {
			tokens++
			inWord = true
		}
	}
	// Add punctuation tokens
	for _, r := range text {
		if strings.ContainsRune(".,!?;:\"'()[]{}", r) { tokens++ }
	}
	fmt.Printf(`{"chars":%d,"words":%d,"lines":%d,"tokens_estimate":%d}`, chars, words, lines, tokens)
	fmt.Println()
}
