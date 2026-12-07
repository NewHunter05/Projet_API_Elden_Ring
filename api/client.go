package api

import (
	"json"
)

type Ammos struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Description string, `json:"description"`
	Type string, `json:"type"`
	Passive string, `json:"passive"`
	AttackPower {name: string, amount: int}, `json:"attackPower"`
}
type Armors struct {
	ID string, `json:"id"`
	Name string,  `json:"name"`
	Image string,  `json:"image"`
	Description string, `json:"description"`
	Category string, `json:"category"`
	Weight int, `json:"weight"`
	DmgNegation {name: string, amount: int}, `json:"dmgNegation"`
	Resistance {name: string, amount: int}, `json:"resistance"`
}
type AshOfWar struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Description string, `json:"description"`
	Affinity string, `json:"affinity"`
	Skill string, `json:"skill"`
}
type Bosses struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Region string, `json:"region"`
	Description string, `json:"description"`
	Location string, `json:"location"`
	Drops []string, `json:"drops"`
	HealthPoints string, `json:"healthPoints"`
}
type Classes struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string,  `json:"image"`
	Description string, `json:"description"`
	Stats { level: int, vigor: int, mind: int, endurance: int, strength: int, dexterity: int, intelligence: int, faith: int, arcane: int }, `json:"stats"`
}
type Creatures struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Description string, `json:"description"`
	Location string, `json:"location"`
	Drops []string, `json:"drops"`
}
type Incantations struct {
	ID string,  `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Description string, `json:"description"`
	Type string, `json:"type"`
	Cost int, `json:"cost"`
	Slots int, `json:"slots"`
	Effects string, `json:"effects"`
	Requirements { name: string, amount: int}, `json:"requires"`
}
type Items struct {
	ID string,  `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Description string, `json:"description"`
	Type string, `json:"type"`
	Effect string, `json:"effect"`
}
type Locations struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Region string, `json:"region"`
	Description string, `json:"description"`
}
type NPCs struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Quote string, `json:"quote"`
	Role string, `json:"role"`
	Location string, `json:"location"`
}
type Shields struct {
	ID string, `json:"id"`
	Name string, `json:"name"`
	Image string, `json:"image"`
	Description string, `json:"description"`
	Category string, `json:"category"`
	Weight int, `json:"weight"`
	Attack {name: string, amount: int}, `json:"attack"`
	Defence {name: string, amount: int}, `json:"defence"`
	RequiredAttributes {name: string, amount: int}, `json:"requiredAttributes"`
	ScalesWith {name: string, scaling: string}, `json:"scalesWith"`
}