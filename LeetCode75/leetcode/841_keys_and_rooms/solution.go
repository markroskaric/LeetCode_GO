package main

import (
	"fmt"
)

func main() {
	rooms := [][]int{
		{1},
		{2},
		{3},
		{},
	}
	fmt.Println(canVisitAllRooms(rooms))
}

func canVisitAllRooms(rooms [][]int) bool {
	var (
		visited = make(map[int]bool)
		dfs     func(int)
	)
	dfs = func(roomID int) {
		if visited[roomID] {
			return
		}
		visited[roomID] = true
		for _, key := range rooms[roomID] {
			dfs(key)
		}
	}
	dfs(0)
	return len(visited) == len(rooms)
}
