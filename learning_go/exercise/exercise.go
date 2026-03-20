package exercise

import (
	"fmt"
)

type Item struct {
	Name string
	Type string
}

type Player struct {
	Name      string
	Inventory []Item
}

func (player *Player) PickUpItem(item Item) Player {
	player.Inventory = append(player.Inventory, item)
	return *player
}

func (player *Player) DropItem(item Item) Player {
	fmt.Printf("Player items before drop: %v\n", player.Inventory)
	for index, itemInInventory := range player.Inventory {
		if itemInInventory.Name == item.Name {
			// Takes the items from start up to (but not including) index [:index]
			// Takes the items from index + 1 up to the end
			player.Inventory = append(player.Inventory[:index], player.Inventory[index+1:]...)
		}
	}
	fmt.Printf("Player items after drop: %v\n", player.Inventory)

	return *player
}

func (player *Player) UseItem(item Item) Player {
	fmt.Printf("Item Name: %s (In Use) \n", item.Name)
	player.DropItem(item)
	return *player
}

func Exercise() []Player {
	item1 := Item{
		Name: "Jersey",
		Type: "Clothing",
	}
	items := []Item{
		{"Ball", "Tool"},
		{"Bat", "Tool"},
		{"Hat", "Clothing"},
		{"Cleats", "Clothing"},
	}

	player1 := Player{
		Name:      "John James",
		Inventory: items,
	}
	player2 := Player{
		Name:      "Jack James",
		Inventory: items,
	}

	player1.PickUpItem(item1)

	player2.DropItem(items[3])
	player2.UseItem(items[0])

	players := []Player{player1, player2}
	return players
}
