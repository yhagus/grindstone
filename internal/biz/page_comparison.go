package biz

import (
	"encoding/json"
	"hash/maphash"
	"slices"
	"strings"
	"unicode"
)

// PageChangeKind says what became of a part of a page.
type PageChangeKind string

const (
	PageUnchanged   PageChangeKind = "unchanged"
	PageAdded       PageChangeKind = "added"
	PageRemoved     PageChangeKind = "removed"
	PagePartChanged PageChangeKind = "changed"
)

// PageComparison is what changed between two states of a page.
type PageComparison struct {
	// Blocks are those at the top of both states, in their order.
	Blocks []PageBlockChange
	// Simplified is set when the states differ so much that comparing them wholly would take too
	// long. Some blocks or texts then count as removed and added although parts of them are the same.
	Simplified bool
}

// PageBlockChange is a block of a comparison.
type PageBlockChange struct {
	Kind PageChangeKind
	// Node is the block, the earlier one when it was removed. That of a changed block has no
	// content: Children or Text have it.
	Node PageNode
	// Former has the earlier type and attributes of a changed block, and is nil when they are the same.
	Former   *PageNode
	Children []PageBlockChange
	Text     []PageTextChange
}

// PageTextChange is a piece of the text of a changed block.
type PageTextChange struct {
	// Kind is PagePartChanged for the same text in another format.
	Kind PageChangeKind
	Node PageNode
	// Former is Node with its earlier format, for PagePartChanged alone.
	Former *PageNode
}

const (
	// comparisonWork bounds the steps of one comparison, which take well below a second together.
	comparisonWork = 50_000_000
	// maxComparedCells bounds the table for two sequences, and so the memory.
	maxComparedCells = 4_000_000
	// maxComparedWords is how many words of a block say what it is like.
	maxComparedWords = 2_000
	// maxTextPieces bounds the answer, which needs more room for each piece than for the text in it.
	maxTextPieces = 50_000
	// alikeBlocks is the part of their words that two blocks share when one became the other. For
	// blocks of two types, such as a paragraph that became a heading, more has to be the same.
	alikeBlocks, alikeAcrossTypes = 0.3, 0.6
)

// ComparePages returns how the content after differs from before. It knows no node by its name, so it needs
// no change for a new one in pageNodes.
func ComparePages(before, after PageNode) PageComparison {
	c := &comparer{seed: maphash.MakeSeed(), work: comparisonWork, pieces: maxTextPieces}
	from, to := c.blocksOf(before.Content), c.blocksOf(after.Content)
	return PageComparison{Blocks: c.compare(from, to), Simplified: c.simplified}
}

// KeptBlocks returns the pairs of positions of blocks that are the same in both lists, in order. Content that
// becomes current should leave these alone.
func KeptBlocks(before, after []PageNode) [][2]int {
	c := &comparer{seed: maphash.MakeSeed(), work: comparisonWork}
	return c.align(hashes(c.blocksOf(before)), hashes(c.blocksOf(after)))
}

type comparer struct {
	seed maphash.Seed
	// work and pieces are what is left of comparisonWork and maxTextPieces.
	work, pieces int
	simplified   bool
}

// comparedBlock is a node with what comparing it needs. Its hash stands for the whole node: the seed is random,
// so nobody can make two that differ have the same one.
type comparedBlock struct {
	node     PageNode
	hash     uint64
	children []comparedBlock
	// words are the sorted hashes of the words inside. Only comparer.wordsOf reads them.
	words []uint64
	read  bool
}

// blocksOf returns the nodes with their hashes, or nil for none.
func (c *comparer) blocksOf(nodes []PageNode) []comparedBlock {
	blocks := make([]comparedBlock, len(nodes))
	for i, n := range nodes {
		b := comparedBlock{node: n}
		var h maphash.Hash
		h.SetSeed(c.seed)
		h.WriteString(headOf(n))
		if !holdsText(n) {
			b.children = c.blocksOf(n.Content)
			for _, child := range b.children {
				maphash.WriteComparable(&h, child.hash)
			}
		} else {
			for _, child := range n.Content {
				h.WriteString(headOf(child))
			}
		}
		b.hash = h.Sum64()
		blocks[i] = b
	}
	return blocks
}

// headOf returns what a node has besides its content, as one string.
func headOf(n PageNode) string {
	n.Content = nil
	// Maps are encoded in the order of their keys, and what a page can have is always encodable.
	encoded, _ := json.Marshal(n)
	return string(encoded)
}

// holdsText reports whether n is a block with a line of text, and no other blocks, inside.
func holdsText(n PageNode) bool {
	holds := pageNodes[n.Type].holds
	return slices.Contains(holds, inlineNodes) || slices.Contains(holds, pageText)
}

func hashes(blocks []comparedBlock) []uint64 {
	list := make([]uint64, len(blocks))
	for i, b := range blocks {
		list[i] = b.hash
	}
	return list
}

// spend takes steps from what is left, and reports false once that is not enough.
func (c *comparer) spend(steps int) bool {
	if steps > c.work {
		c.simplified = true
		return false
	}
	c.work -= steps
	return true
}

// compare returns the blocks of both lists, each with what became of it.
func (c *comparer) compare(from, to []comparedBlock) []PageBlockChange {
	var changes []PageBlockChange
	i, j := 0, 0
	for _, same := range append(c.align(hashes(from), hashes(to)), [2]int{len(from), len(to)}) {
		changes = append(changes, c.compareGap(from[i:same[0]], to[j:same[1]])...)
		if same[1] < len(to) {
			changes = append(changes, PageBlockChange{Kind: PageUnchanged, Node: to[same[1]].node})
		}
		i, j = same[0]+1, same[1]+1
	}
	return changes
}

// compareGap is compare for lists without a block in common.
func (c *comparer) compareGap(from, to []comparedBlock) []PageBlockChange {
	var changes []PageBlockChange
	i, j := 0, 0
	for _, alike := range append(c.pairAlike(from, to), [2]int{len(from), len(to)}) {
		changes = append(changes, c.replaced(from[i:alike[0]], to[j:alike[1]])...)
		if alike[1] < len(to) {
			changes = append(changes, c.changed(from[alike[0]], to[alike[1]]))
		}
		i, j = alike[0]+1, alike[1]+1
	}
	return changes
}

// replaced returns the changes for lists without blocks that are alike. As many of the same types stand for each
// other, such as the cells of a row in which every number is another one.
func (c *comparer) replaced(from, to []comparedBlock) []PageBlockChange {
	var changes []PageBlockChange
	if slices.EqualFunc(from, to, func(a, b comparedBlock) bool { return a.node.Type == b.node.Type }) {
		for i := range from {
			changes = append(changes, c.changed(from[i], to[i]))
		}
		return changes
	}
	for _, b := range from {
		changes = append(changes, PageBlockChange{Kind: PageRemoved, Node: b.node})
	}
	for _, b := range to {
		changes = append(changes, PageBlockChange{Kind: PageAdded, Node: b.node})
	}
	return changes
}

// changed returns the change from one block to another that differs. Both hold text, or neither does.
func (c *comparer) changed(from, to comparedBlock) PageBlockChange {
	change := PageBlockChange{Kind: PagePartChanged, Node: PageNode{Type: to.node.Type, Attrs: to.node.Attrs}}
	if former := (PageNode{Type: from.node.Type, Attrs: from.node.Attrs}); headOf(former) != headOf(change.Node) {
		change.Former = &former
	}
	if holdsText(to.node) {
		change.Text = c.compareText(from.node.Content, to.node.Content)
	} else {
		change.Children = c.compare(from.children, to.children)
	}
	return change
}

// pairAlike returns the pairs of positions of blocks of which one probably became the other, in order: those
// that have the most words in common together.
func (c *comparer) pairAlike(from, to []comparedBlock) [][2]int {
	n, m := len(from), len(to)
	if n == 0 || m == 0 {
		return nil
	}
	if n*m > maxComparedCells || !c.spend(n*m) {
		c.simplified = true
		return nil
	}
	alike := make([]float32, n*m)
	for i := range from {
		for j := range to {
			a, b := c.wordsOf(&from[i]), c.wordsOf(&to[j])
			if !c.spend(len(a) + len(b)) {
				return nil
			}
			alike[i*m+j] = alikeness(from[i].node, to[j].node, a, b)
		}
	}
	// best holds the highest sum for what follows two positions.
	best := make([]float32, (n+1)*(m+1))
	at := func(i, j int) *float32 { return &best[i*(m+1)+j] }
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			*at(i, j) = max(*at(i+1, j), *at(i, j+1))
			if a := alike[i*m+j]; a > 0 {
				*at(i, j) = max(*at(i, j), a+*at(i+1, j+1))
			}
		}
	}
	var pairs [][2]int
	for i, j := 0, 0; i < n && j < m; {
		a := alike[i*m+j]
		switch {
		case a > 0 && *at(i, j) == a+*at(i+1, j+1):
			pairs = append(pairs, [2]int{i, j})
			i++
			j++
		case *at(i, j) == *at(i+1, j):
			i++
		default:
			j++
		}
	}
	return pairs
}

// alikeness returns which part of their words the blocks share, and 0 when that is too little for one to have
// become the other.
func alikeness(from, to PageNode, a, b []uint64) float32 {
	least := float32(alikeBlocks)
	if from.Type != to.Type {
		if !holdsText(from) || !holdsText(to) {
			return 0
		}
		least = alikeAcrossTypes
	}
	shared := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] < b[j]:
			i++
		case a[i] > b[j]:
			j++
		default:
			shared++
			i++
			j++
		}
	}
	if part := 2 * float32(shared) / float32(max(1, len(a)+len(b))); part >= least {
		return part
	}
	return 0
}

// wordsOf returns the sorted hashes of the words and other nodes in the lines of b, and of a long block only the
// lowest. Those are as good as drawn at random, and the same words of two blocks are drawn from both.
func (c *comparer) wordsOf(b *comparedBlock) []uint64 {
	if b.read {
		return b.words
	}
	b.read = true
	if !holdsText(b.node) {
		for i := range b.children {
			b.words = append(b.words, c.wordsOf(&b.children[i])...)
		}
	} else {
		for _, t := range tokensOf(b.node.Content) {
			if !t.blank() {
				b.words = append(b.words, maphash.String(c.seed, t.key))
			}
		}
	}
	slices.Sort(b.words)
	if len(b.words) > maxComparedWords {
		b.words = slices.Clip(b.words[:maxComparedWords])
	}
	return b.words
}

// align returns the pairs of positions with the same value, in order: as many as it finds with the work that is
// left. It finds the most when the lists or what differs in them are short.
func (c *comparer) align(a, b []uint64) [][2]int {
	var pairs [][2]int
	begin := 0
	for begin < min(len(a), len(b)) && a[begin] == b[begin] {
		pairs = append(pairs, [2]int{begin, begin})
		begin++
	}
	end := 0
	for end < min(len(a), len(b))-begin && a[len(a)-1-end] == b[len(b)-1-end] {
		end++
	}
	for _, p := range c.alignMiddle(a[begin:len(a)-end], b[begin:len(b)-end]) {
		pairs = append(pairs, [2]int{p[0] + begin, p[1] + begin})
	}
	for i := end; i > 0; i-- {
		pairs = append(pairs, [2]int{len(a) - i, len(b) - i})
	}
	return pairs
}

func (c *comparer) alignMiddle(a, b []uint64) [][2]int {
	n, m := len(a), len(b)
	if n == 0 || m == 0 {
		return nil
	}
	if n*m <= maxComparedCells {
		if !c.spend(n * m) {
			return nil
		}
		return longestCommon(a, b)
	}
	if !c.spend(n + m) {
		return nil
	}
	// Too long for a table. What is there once in both holds the rest together.
	anchors := commonAnchors(a, b)
	if len(anchors) == 0 {
		c.simplified = true
		return nil
	}
	var pairs [][2]int
	i, j := 0, 0
	for _, anchor := range append(anchors, [2]int{n, m}) {
		for _, p := range c.align(a[i:anchor[0]], b[j:anchor[1]]) {
			pairs = append(pairs, [2]int{p[0] + i, p[1] + j})
		}
		if anchor[0] < n {
			pairs = append(pairs, anchor)
		}
		i, j = anchor[0]+1, anchor[1]+1
	}
	return pairs
}

// longestCommon returns the pairs of a longest common subsequence.
func longestCommon(a, b []uint64) [][2]int {
	width := len(b) + 1
	// length holds that of the subsequence of what follows two positions.
	length := make([]int32, (len(a)+1)*width)
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				length[i*width+j] = length[(i+1)*width+j+1] + 1
			} else {
				length[i*width+j] = max(length[(i+1)*width+j], length[i*width+j+1])
			}
		}
	}
	var pairs [][2]int
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			pairs = append(pairs, [2]int{i, j})
			i++
			j++
		case length[(i+1)*width+j] >= length[i*width+j+1]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// commonAnchors returns the pairs of positions of values that both lists have once, without those that would
// cross others.
func commonAnchors(a, b []uint64) [][2]int {
	type place struct{ inA, inB, timesA, timesB int }
	places := map[uint64]place{}
	for i, value := range a {
		p := places[value]
		p.inA, p.timesA = i, p.timesA+1
		places[value] = p
	}
	for j, value := range b {
		p := places[value]
		p.inB, p.timesB = j, p.timesB+1
		places[value] = p
	}
	var pairs [][2]int
	for _, value := range a {
		if p := places[value]; p.timesA == 1 && p.timesB == 1 {
			pairs = append(pairs, [2]int{p.inA, p.inB})
		}
	}
	// The longest increasing subsequence of the positions in b. last[k] is the pair that ends the best one with k+1
	// pairs, and before the pair that precedes each in it.
	var last []int
	before := make([]int, len(pairs))
	for i, p := range pairs {
		k, _ := slices.BinarySearchFunc(last, p[1], func(at, inB int) int { return pairs[at][1] - inB })
		before[i] = -1
		if k > 0 {
			before[i] = last[k-1]
		}
		if k == len(last) {
			last = append(last, i)
		} else {
			last[k] = i
		}
	}
	if len(last) == 0 {
		return nil
	}
	var anchors [][2]int
	for i := last[len(last)-1]; i >= 0; i = before[i] {
		anchors = append(anchors, pairs[i])
	}
	slices.Reverse(anchors)
	return anchors
}

// textToken is a word, a space, another character or a node in a line of text.
type textToken struct {
	// key is the same for tokens that differ in their format only.
	key  string
	node PageNode
	// format stands for the marks.
	format string
}

// blank reports whether t is nothing but space.
func (t textToken) blank() bool {
	return t.node.Type == pageText && strings.TrimSpace(t.node.Text) == ""
}

func tokensOf(line []PageNode) []textToken {
	var tokens []textToken
	for _, n := range line {
		if n.Type != pageText {
			tokens = append(tokens, textToken{key: headOf(n), node: n})
			continue
		}
		format := headOf(PageNode{Marks: n.Marks})
		for _, word := range splitWords(n.Text) {
			tokens = append(tokens, textToken{key: word, node: PageNode{Type: pageText, Text: word, Marks: n.Marks}, format: format})
		}
	}
	return tokens
}

// splitWords returns the text in pieces: words, spaces, and each other character. A character of a script without
// spaces between words is a piece too, and what belongs to a character before it stays with that.
func splitWords(text string) []string {
	const (
		other = iota
		word
		space
	)
	var pieces []string
	begin, former, joined := 0, other, false
	for i, r := range text {
		kind := other
		switch {
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana):
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '_':
			kind = word
		case unicode.IsSpace(r):
			kind = space
		}
		const joiner = '\u200d'
		// Accents, variants, skin tones and emoji that a joiner connects.
		attached := unicode.IsMark(r) || r == joiner || joined || r >= 0x1f3fb && r <= 0x1f3ff
		joined = r == joiner
		if i > 0 && attached {
			continue
		}
		if i > 0 && (kind != former || kind == other) {
			pieces = append(pieces, text[begin:i])
			begin = i
		}
		former = kind
	}
	if begin < len(text) {
		pieces = append(pieces, text[begin:])
	}
	return pieces
}

// compareText returns the text of both lines in pieces, each with what became of it.
func (c *comparer) compareText(from, to []PageNode) []PageTextChange {
	a, b := tokensOf(from), tokensOf(to)
	keys := func(tokens []textToken) []uint64 {
		list := make([]uint64, len(tokens))
		for i, t := range tokens {
			list[i] = maphash.String(c.seed, t.key)
		}
		return list
	}
	pairs := withoutIslands(a, b, c.align(keys(a), keys(b)))
	var joined textLine
	i, j := 0, 0
	for _, same := range append(pairs, [2]int{len(a), len(b)}) {
		for ; i < same[0]; i++ {
			joined.add(PageRemoved, a[i], nil)
		}
		for ; j < same[1]; j++ {
			joined.add(PageAdded, b[j], nil)
		}
		if i == len(a) || j == len(b) {
			continue
		}
		if a[i].format == b[j].format {
			joined.add(PageUnchanged, b[j], nil)
		} else {
			joined.add(PagePartChanged, b[j], &a[i])
		}
		i++
		j++
	}
	line := joined.pieces()
	if len(line) > c.pieces {
		c.simplified = true
		line = nil
		for _, n := range from {
			line = append(line, PageTextChange{Kind: PageRemoved, Node: n})
		}
		for _, n := range to {
			line = append(line, PageTextChange{Kind: PageAdded, Node: n})
		}
	}
	c.pieces = max(0, c.pieces-len(line))
	return line
}

// withoutIslands drops the pairs of spaces that alone stay between changes on both sides, so that several other
// words in a row read as one change.
func withoutIslands(a, b []textToken, pairs [][2]int) [][2]int {
	// apart reports whether something was changed between two pairs that follow each other.
	apart := func(p, next [2]int) bool { return next[0]-p[0] > 1 && next[1]-p[1] > 1 }
	var kept [][2]int
	former := [2]int{-1, -1}
	for begin := 0; begin < len(pairs); {
		end, blank := begin, true
		for {
			blank = blank && a[pairs[end][0]].blank()
			end++
			if end == len(pairs) || pairs[end][0]-pairs[end-1][0] > 1 || pairs[end][1]-pairs[end-1][1] > 1 {
				break
			}
		}
		next := [2]int{len(a), len(b)}
		if end < len(pairs) {
			next = pairs[end]
		}
		if !blank || !apart(former, pairs[begin]) || !apart(pairs[end-1], next) {
			kept = append(kept, pairs[begin:end]...)
		}
		former = pairs[end-1]
		begin = end
	}
	return kept
}

// textLine gathers tokens and joins those that belong together.
type textLine []textRun

// textRun is several tokens in a row with the same change and format.
type textRun struct {
	kind   PageChangeKind
	first  textToken
	former *textToken
	words  []string
}

// add appends a token. former is the token with its earlier format, or nil.
func (l *textLine) add(kind PageChangeKind, t textToken, former *textToken) {
	if len(*l) > 0 {
		last := &(*l)[len(*l)-1]
		if last.kind == kind && last.first.node.Type == pageText && t.node.Type == pageText && last.first.format == t.format &&
			(former == nil || last.former.format == former.format) {
			last.words = append(last.words, t.node.Text)
			return
		}
	}
	*l = append(*l, textRun{kind: kind, first: t, former: former, words: []string{t.node.Text}})
}

func (l textLine) pieces() []PageTextChange {
	pieces := make([]PageTextChange, len(l))
	for i, run := range l {
		pieces[i] = PageTextChange{Kind: run.kind, Node: run.first.node}
		pieces[i].Node.Text = strings.Join(run.words, "")
		if run.former != nil {
			former := run.former.node
			former.Text = pieces[i].Node.Text
			pieces[i].Former = &former
		}
	}
	return pieces
}
