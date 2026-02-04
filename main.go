package main

import (
    "bufio"
    "fmt"
    "os"
    "sort"
    "strings"
)

func main() {
    fmt.Println("=== Problem 1: Sort Characters ===")
    sortCharacters()

    fmt.Println("\n=== Problem 2: PSBB Minimum Bus ===")
    minBuses()
}

func sortCharacters() {
    reader := bufio.NewReader(os.Stdin)
    fmt.Print("Input one line of words (S): ")
    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(strings.ToLower(input))

    vowels := "aeiou"
    var vowelChars, consonantChars strings.Builder

    for _, ch := range input {
        if ch == ' ' {
            continue
        }
        if strings.ContainsRune(vowels, ch) {
            vowelChars.WriteRune(ch)
        } else if ch >= 'a' && ch <= 'z' {
            consonantChars.WriteRune(ch)
        }
    }

    fmt.Println("Vowel Characters:", vowelChars.String())
    fmt.Println("Consonant Characters:", consonantChars.String())
}

func minBuses() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Input the number of families: ")
    lineN, _ := reader.ReadString('\n')
    lineN = strings.TrimSpace(lineN)
    var n int
    fmt.Sscanf(lineN, "%d", &n)

    fmt.Print("Input the number of members in the family (separated by a space): ")
    line, _ := reader.ReadString('\n')
    line = strings.TrimSpace(line)
    parts := strings.Fields(line)

    if len(parts) != n {
        fmt.Println("Input must be equal with count of family")
        return
    }

    families := make([]int, n)
    for i, p := range parts {
        fmt.Sscanf(p, "%d", &families[i])
    }

    // Sort descending
    sort.Slice(families, func(i, j int) bool {
        return families[i] > families[j]
    })

    buses := 0
    used := make([]bool, n)

    for i := 0; i < n; i++ {
        if used[i] {
            continue
        }
        used[i] = true
        buses++
        for j := n - 1; j > i; j-- {
            if !used[j] && families[i]+families[j] <= 4 {
                used[j] = true
                break
            }
        }
    }

    fmt.Println("Minimum bus required is:", buses)
}
