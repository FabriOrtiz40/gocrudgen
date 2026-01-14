package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Ask(label string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s: ", label)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
