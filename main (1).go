package main

import (
	"strings"
)

/*
код писать в этом файле
наверняка у вас будут какие-то структуры с методами, глобальные переменные ( тут можно ), функции
*/
type World struct {
	Locations  []string
	IsDoorOpen bool
}

type Person struct {
	Location  string
	Inventory map[string]bool
}

var person Person
var world World

func (w *World) lookAround(p Person) string {
	switch p.Location {
	case "кухня":
		if person.Inventory["рюкзак"] && person.Inventory["чай"] {
			return "ты находишься на кухне, надо идти в универ. можно пройти - коридор"
		}
		if person.Inventory["рюкзак"] {
			return "ты находишься на кухне, на столе: чай, надо идти в универ. можно пройти - коридор"
		}
		return "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"
	case "комната":
		if person.Inventory["ключи"] && person.Inventory["рюкзак"] && person.Inventory["конспекты"] {
			return "пустая комната. можно пройти - коридор"
		}
		if person.Inventory["ключи"] && person.Inventory["рюкзак"] && !person.Inventory["конспекты"] {
			return "на столе: конспекты. можно пройти - коридор"
		}
		if person.Inventory["рюкзак"] && !person.Inventory["ключи"] && !person.Inventory["конспекты"] {
			return "на столе: ключи, конспекты. можно пройти - коридор"
		}
		if person.Inventory["рюкзак"] && !person.Inventory["ключи"] && person.Inventory["конспекты"] {
			return "на столе: ключи. можно пройти - коридор"
		}
		return "на столе: ключи, конспекты, на стуле: рюкзак. можно пройти - коридор"
	default:
		//fmt.Print("что-то не взято")
		return ""
	}
}

func isAllowedToGo(location string) (bool, string) {
	if location == "улица" && person.Location == "коридор" {
		return true, ""
	}
	if person.Location == "коридор" && location != "улица" {
		person.Location = location
		return true, ""
	}
	return false, "нет пути в " + location
}

func (w *World) goTo(destination string) string {
	isOk, notAllowed := isAllowedToGo(destination)
	switch destination {
	case "коридор":
		person.Location = "коридор"
		return "ничего интересного. можно пройти - кухня, комната, улица"
	case "комната":
		if isOk {
			return "ты в своей комнате. можно пройти - коридор"
		}
		return notAllowed
	case "кухня":
		if isOk {
			return "кухня, ничего интересного. можно пройти - коридор"
		}
		return notAllowed
	case "улица":
		if isOk && world.IsDoorOpen {
			person.Location = "улица"
			return "на улице весна. можно пройти - домой"
		}
		if isOk && !world.IsDoorOpen {
			return "дверь закрыта"
		}
		return notAllowed
	case "домой":
		if person.Location == "улица" {
			return "ничего интересного. можно пройти - кухня, комната, улица"
		}
		return "неизвестная команда"
	default:
		//fmt.Print("го ту")
		return ""
	}
}

func (w *World) putOn(thing string) string {
	if person.Inventory[thing] {
		return "нет такого"
	}
	if thing == "рюкзак" {
		person.Inventory["рюкзак"] = true
		return "вы надели: рюкзак"
	}
	return "нет такого"
}

func (w *World) takeThing(thing string) string {
	if !person.Inventory["рюкзак"] {
		return "некуда класть"
	}
	switch thing {
	case "ключи":
		if person.Inventory["ключи"] {
			return "нет такого"
		}
		person.Inventory["ключи"] = true
		return "предмет добавлен в инвентарь: ключи"
	case "конспекты":
		if person.Inventory["конспекты"] {
			return "нет такого"
		}
		person.Inventory["конспекты"] = true
		return "предмет добавлен в инвентарь: конспекты"
	case "чай":
		if person.Inventory["чай"] {
			return "нет такого"
		}
		person.Inventory["чай"] = true
		return "предмет добавлен в инвентарь: чай"
	default:
		return "нет такого"
	}
}

func (w *World) useThing(thing, forWhat string) string {
	if person.Inventory[thing] {
		switch thing {
		case "ключи":
			if forWhat != "дверь" {
				return "не к чему применить"
			}
			world.IsDoorOpen = true
			return "дверь открыта"
		default:
			return ""
		}
	}
	return "нет предмета в инвентаре - " + thing
}

func initGame() {
	/*
		эта функция инициализирует игровой мир - все комнаты
		если что-то было - оно корректно перезатирается
	*/
	person.Inventory = make(map[string]bool)

	world.Locations = make([]string, 0)
	world.Locations = append(world.Locations, "коридор")
	world.Locations = append(world.Locations, "кухня")
	world.Locations = append(world.Locations, "комната")
	world.Locations = append(world.Locations, "улица")
	world.Locations = append(world.Locations, "домой")
	world.IsDoorOpen = false

	person.Location = "кухня"
}

func handleCommand(command string) string {
	/*
		данная функция принимает команду от "пользователя"
		и наверняка вызывает какой-то другой метод или функцию у "мира" - списка комнат
	*/
	commandSplit := strings.Split(command, " ")
	for cmd := range commandSplit {
		switch commandSplit[cmd] {
		case "осмотреться":
			return world.lookAround(person)
		case "идти":
			if len(commandSplit) < 2 {
				return "неизвестная команда"
			}
			destination := commandSplit[cmd+1]
			ans := world.goTo(destination)
			return ans
		case "надеть":
			if len(commandSplit) < 2 {
				return "неизвестная команда"
			}
			return world.putOn(commandSplit[cmd+1])
		case "взять":
			if len(commandSplit) < 2 {
				return "неизвестная команда"
			}
			return world.takeThing(commandSplit[cmd+1])
		case "применить":
			if len(commandSplit) < 3 {
				return "неизвестная команда"
			}
			return world.useThing(commandSplit[cmd+1], commandSplit[cmd+2])
		default:
			return "неизвестная команда"
		}
	}
	return "not implemented"
}

func main() {
	/*
		в этой функции можно ничего не писать,
		но тогда у вас не будет работать через go run main.go
		очень круто будет сделать построчный ввод команд тут, хотя это и не требуется по заданию
	*/
	// for caseNum, commands := range game0cases {
	// 	initGame()
	// 	for _, item := range commands {
	// 		answer := handleCommand(item.command)
	// 		if answer != item.answer {
	// 			t.Error("case:", caseNum, item.step,
	// 				"\n\tcmd:", item.command,
	// 				"\n\tresult:  ", answer,
	// 				"\n\texpected:", item.answer)
	// 		}
	// 	}
	// }
}
