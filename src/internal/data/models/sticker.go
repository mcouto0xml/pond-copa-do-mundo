package models

import(
	"gorm.io/gorm"
)


type Sticker struct{
	gorm.Model
	Number 		string 		`gorm:"not null"`
	Type		Type      	`gorm:"not null"`
	Position	Position 	`gorm:"not null"`
}

type Type string
const (
	Common			Type	= "common" 
	Brilliant 		Type	= "brilliant"
	GoldLegends  	Type 	= "gold_legends"
	BronzeLegends	Type	= "bronze_legends"
)

type Position string
const (
	Goalkeeper		Position	= "goalkeeper"
	Defender		Position	= "defender"
	Midfielder		Position	= "midfielder"
	Striker			Position	= "striker"
)