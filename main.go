package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func main() {
	sc := bufio.NewScanner(os.Stdin)
	count := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && len(line) < 81 { count++ }
	}
	fmt.Printf("tar_headers=%d\n", count)
}