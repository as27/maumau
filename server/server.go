package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/as27/maumau/game"
	"log"
	"net/http"
	"time"
)

type Server struct {
	game    *game.Game
	port    string
	calc    int
	router  *http.ServeMux
	clients []*client
	msg     chan []byte
	Server  *http.Server
}

func NewServer(port string, calc int) *Server {
	return &Server{
		game:   game.NewGame(),
		port:   port,
		calc:   calc,
		router: http.NewServeMux(),
		Server: &http.Server{
			Addr:           port,
			ReadTimeout:    10 * time.Second,
			WriteTimeout:   10 * time.Second,
			MaxHeaderBytes: 1 << 20,
		},
	}
}

func (s *Server) Run() error {
	s.routes()
	s.Server.Handler = s.router
	return s.Server.ListenAndServe()
}

func (s *Server) sendState() {

	for _, c := range s.clients {
		buf := &bytes.Buffer{}
		enc := json.NewEncoder(buf)
		enc.SetIndent("", "  ")
		s.game.State()
		ps, _ := s.playerState(c.playerID)
		err := enc.Encode(ps)
		if err != nil {
			log.Println("sendState encoding error:", err)
		}
		b := buf.Bytes()
		c.messages <- b
	}
}

type PlayerState struct {
	Player   game.Player   `json:"player"`
	Oponents []game.Player `json:"oponent"`
	HeapHead game.Card     `json:"heap_head"`
}

func (s *Server) playerState(id string) (PlayerState, bool) {
	ps := PlayerState{}
	found := false
	s.game.State()
	for _, p := range s.game.Players {
		switch p.ID {
		case id:
			ps.Player = *p
			found = true
		default:
			// Hide oponent cards and id
			oponent := game.Player{
				ID:   "",
				Name: p.Name,
				Cards: &game.CardStack{
					Cards: make([]game.Card, len(p.Cards.Cards)),
				},
			}
			for i := range p.Cards.Cards {
				oponent.Cards.Cards[i].Color = "back"
			}
			ps.Oponents = append(ps.Oponents, oponent)
		}
	}
	ps.HeapHead = s.game.HeapHead
	// Just show the label for the HeapHead
	// so  9 - 3 is shown instead of the value
	ps.HeapHead.Value = ps.HeapHead.Label
	return ps, found
}

func (s *Server) runGame() {
	for {
		fmt.Print("implement me!")
	}
}
