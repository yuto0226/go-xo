package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	PlayerX = 'X'
	PlayerO = 'O'
	Empty   = '.'

	StateInProgress = 0
	StateWinX       = 1
	StateWinO       = 2
	StateDraw       = 3

	ScoreInf = 1000
	ScoreWin = 100

	BoardRow = 3
	BoardCol = 3
)

type Move struct {
	r, c int
}

type Game struct {
	board   [BoardRow][BoardCol]rune
	history [BoardRow*BoardCol + 1]Move
	step    int
	turn    rune
	rng     *rand.Rand
}

func (g Game) printBoard() {
	fmt.Print("\033[2J\033[H")
	fmt.Print("\n  ")
	for i := range BoardCol {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	for i, row := range g.board {
		fmt.Printf("%d ", i)
		for _, r := range row {
			fmt.Printf("%c ", r)
		}
		fmt.Println()
	}
}

func NewGame() Game {
	source := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(source)
	g := Game{
		turn: PlayerX,
		rng:  rng,
	}

	for i, row := range g.board {
		for j := range row {
			g.board[i][j] = Empty
		}
	}

	for i := range g.history {
		g.history[i] = Move{-1, -1}
	}

	g.step = 0

	return g
}

func (g Game) isLegal(m Move) bool {
	return m.r < 3 && m.c < 3 && m.r >= 0 && m.c >= 0 && g.board[m.r][m.c] == Empty
}

func (g Game) checkOutcome() int {
	lines := [][3]Move{
		{{0, 0}, {0, 1}, {0, 2}},
		{{1, 0}, {1, 1}, {1, 2}},
		{{2, 0}, {2, 1}, {2, 2}},
		{{0, 0}, {1, 0}, {2, 0}},
		{{0, 1}, {1, 1}, {2, 1}},
		{{0, 2}, {1, 2}, {2, 2}},
		{{0, 0}, {1, 1}, {2, 2}},
		{{0, 2}, {1, 1}, {2, 0}},
	}

	for _, l := range lines {
		a, b, c := l[0], l[1], l[2]
		if g.board[a.r][a.c] != Empty &&
			g.board[a.r][a.c] == g.board[b.r][b.c] &&
			g.board[b.r][b.c] == g.board[c.r][c.c] {
			if g.board[a.r][a.c] == PlayerX {
				return StateWinX
			}
			return StateWinO
		}
	}
	// check for draw
	for _, row := range g.board {
		for _, val := range row {
			if val == Empty {
				return StateInProgress
			}
		}
	}

	return StateDraw
}

func (g Game) makeMove(m Move) (Game, bool) {
	if !g.isLegal(m) {
		return g, false
	}

	g.board[m.r][m.c] = g.turn
	g.history[g.step] = m
	g.step++

	if g.turn == PlayerX {
		g.turn = PlayerO
	} else {
		g.turn = PlayerX
	}
	return g, true
}

func (g Game) unMake() Game {
	g.history[g.step] = Move{-1, -1}
	g.step--
	return g
}

func (g Game) minmax(depth int, alpha int, beta int) (int, int, int) {
	if depth == 0 {
		return 0, -1, -1
	}

	state := g.checkOutcome()

	switch state {
	case StateWinX:
		return ScoreWin + depth, -1, -1
	case StateWinO:
		return -ScoreWin - depth, -1, -1
	case StateDraw:
		return 0, -1, -1
	}

	var bestScore int
	bestRow, bestCol := -1, -1

	switch g.turn {
	case PlayerX:
		bestScore = -ScoreInf // X 分數越大越有贏面
	case PlayerO:
		bestScore = ScoreInf // O 分數越小越有贏面
	}

	var moves []Move

	for i := range 3 {
		for j := range 3 {
			if g.isLegal(Move{i, j}) {
				moves = append(moves, Move{i, j})
			}
		}
	}

	g.rng.Shuffle(len(moves), func(i, j int) {
		moves[i], moves[j] = moves[j], moves[i]
	})

	for _, m := range moves {
		i, j := m.r, m.c
		nextG := g
		newG, _ := nextG.makeMove(m)
		nextG = newG
		score, _, _ := nextG.minmax(depth-1, alpha, beta)
		switch g.turn {
		case PlayerX:
			if score > bestScore {
				bestScore = score
				bestRow = i
				bestCol = j
			}

			if score > alpha {
				fmt.Printf("[*] update alpha: %d\n", score)
				alpha = score
			}
		case PlayerO:
			if score < bestScore {
				bestScore = score
				bestRow = i
				bestCol = j
			}

			if score < beta {
				fmt.Printf("[*] update beta: %d\n", score)
				beta = score
			}
		}
		if beta <= alpha {
			return bestScore, bestRow, bestCol
		}
	}

	return bestScore, bestRow, bestCol
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("[*] 輸入難度 1 ~ 4: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	depth, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("[!] 難度輸入錯誤, 大魔王模式")
		depth = 10
	}

	g := NewGame()

	var human rune
	if g.rng.Intn(2) != 1 {
		human = PlayerX
	} else {
		human = PlayerO
	}

	for {
		if g.turn == human {
			g.printBoard()
			fmt.Printf("You are %c\n", g.turn)
			fmt.Print("pos: ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)
			parts := strings.Split(input, " ")

			if len(parts) != 2 {
				g.printBoard()
				fmt.Println("[!] 格式錯誤，請重新輸入")
				continue
			}

			row, errR := strconv.Atoi(parts[0])
			col, errC := strconv.Atoi(parts[1])

			if errR != nil || errC != nil {
				g.printBoard()
				fmt.Println("[!] 無效的數字，請重新輸入")
				continue
			}

			newG, ok := g.makeMove(Move{row, col})

			if !ok {
				g.printBoard()
				fmt.Println("[!] 不合法的移動，請重新輸入")
				continue
			}
			g = newG
		} else {
			_, r, c := g.minmax(depth, -ScoreInf, ScoreInf)
			newG, ok := g.makeMove(Move{r, c})
			if !ok {
				g.printBoard()
				fmt.Println("[-] AI 亂下")
				continue
			}
			g = newG
		}

		state := g.checkOutcome()
		if state != StateInProgress {
			g.printBoard()
			switch state {
			case StateWinX:
				fmt.Println("[+] X win the game")
			case StateWinO:
				fmt.Println("[+] O win the game")
			case StateDraw:
				fmt.Println("[*] this game draw")
			}
			break
		}
	}
}
