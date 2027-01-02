package lc0212

// https://leetcode.com/problems/word-search-ii/
func findWords(board [][]byte, words []string) []string {
	trieNodeRoot := &trieNode{}
	for _, word := range words {
		trieNodeRoot.insert(word)
	}

	s := solution{
		board: board,
	}

	for row := range board {
		for col := range board[row] {
			s.dfs(row, col, trieNodeRoot)
		}
	}

	return s.found
}

type solution struct {
	board [][]byte
	found []string
}

func (s *solution) dfs(row, col int, parent *trieNode) {
	if row < 0 || row >= len(s.board) || col < 0 || col >= len(s.board[row]) {
		return
	}

	letter := s.board[row][col]
	if letter == '#' {
		return
	}

	n := parent.children[letter-'a']
	if n == nil {
		return
	}

	if n.word != "" {
		s.found = append(s.found, n.word)
		n.word = "" // report each word once
	}

	s.board[row][col] = '#'

	s.dfs(row-1, col, n)
	s.dfs(row+1, col, n)
	s.dfs(row, col-1, n)
	s.dfs(row, col+1, n)

	s.board[row][col] = letter

	// drop exhausted branches so later cells don't walk them again
	if n.size == 0 && n.word == "" {
		parent.children[letter-'a'] = nil
		parent.size--
	}
}

type trieNode struct {
	children [26]*trieNode
	size     int    // number of non-nil children
	word     string // full word ending at this node, if any
}

func (n *trieNode) insert(word string) {
	node := n
	for i := range word {
		index := word[i] - 'a'
		if node.children[index] == nil {
			node.children[index] = &trieNode{}
			node.size++
		}
		node = node.children[index]
	}
	node.word = word
}
