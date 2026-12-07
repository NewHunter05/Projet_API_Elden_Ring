package api

import (
	"json"
)

type Ammos struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	type string, `json:"type"`
	passive string, `json:"passive"`
	attackPower {name: string, amount: int},
}
type Armors struct {
	id string, `json:"id"`
	name string,  `json:"name"`
	image string,  `json:"image"`
	description string, `json:"description"`
	category string, `json:"category"`
	weight int, `json:"weight"`
	dmgNegation {name: string, amount: int}, `json:"dmgNegation"`
	resistance {name: string, amount: int}, `json:"resistance"`
}
type Ashes of War struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	affinity string, `json:"affinity"`
	skill string, `json:"skill"`
}
type Bosses struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	location string, `json:"location"`
	drops string[], `json:"drops"`
	healthPoints string, `json:"healthPoints"`
}
type Classes struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string,  `json:"image"`
	description string, `json:"description"`
	stats { level: int, vigor: int, mind: int, endurance: int, strength: int, dexterity: int, intelligence: int, faith: int, arcane: int }, `json:"stats"`
}
type Creatures struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	location string, `json:"location"`
	drops string[], `json:"drops"`
}
type Incantations struct {
	id string,  `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	type string, `json:"type"`
	cost int, `json:"cost"`
	slots int, `json:"slots"`
	effects string, `json:"effects"`
	requirements { name: string, amount: int}, `json:"requirements"`
}
type Items struct {
	id string,  `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	type string, `json:"type"`
	effect string, `json:"effect"`
}
type Locations struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
}
type NPCs struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	location string, `json:"location"`
	quote string, `json:"quote"`
}
type Shields struct {
	id string, `json:"id"`
	name string, `json:"name"`
	image string, `json:"image"`
	description string, `json:"description"`
	category string, `json:"category"`
	weight int, `json:"weight"`
	attack {name: string, amount: int}, `json:"attack"`
	defense {name: string, amount: int}, `json:"defense"`
	requiredAttributes {name: string, amount: int}, `json:"requiredAttributes"`
	scalesWith {name: string, scaling: string}, `json:"scalesWith"`
}