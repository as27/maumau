package game

import (
	"github.com/google/uuid"
)

func AddCardGameToStack(cs *CardStack) Event {
	return func(g *Game) {
		g.Stack.Cards = append(cs.Cards, g.Stack.Cards...)
	}
}

func AddPlayer(p *Player) Event {
	return func(g *Game) {
		p.Cards = &CardStack{}
		if p.ID == "" {
			p.ID = uuid.New().String()
		}
		g.Players = append(g.Players, p)
	}
}

func nextPlayer() Event {
	return func(g *Game) {
		g.ActivePlayer++
		if g.ActivePlayer > len(g.Players)-1 {
			g.ActivePlayer = 0
		}
	}
}

// serveGame serves the cards from the stack to the players
func ServeGame() Event {
	return func(g *Game) {
		// a new emtpy hand for every player
		for _, p := range g.Players {
			p.Cards = &CardStack{Cards: []Card{}}
		}
		for i := 1; i <= g.NrCards; i++ {
			for j := range g.Players {
				g.Players[j].Cards.Push(g.Stack.Pop())
			}
		}
		g.Heap.Push(g.Stack.Pop())
	}
}

func TakeCardFromStack(p *Player) Event {
	return func(g *Game) {
		p.Cards.Push(g.Stack.Pop())
	}
}

func PlayCardToHeap(p *Player, i int) Event {
	return func(g *Game) {
		g.Heap.Push(p.Cards.take(i))
	}
}

func RemoveCardsFromHeap() Event {
	return func(g *Game) {
		g.Heap.Cards = []Card{g.Heap.peek()}
	}
}
