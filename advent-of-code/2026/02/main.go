package main

import "log"

func solutionA(program string) int {
	steps := 0
	waypoints := []rune{
		'r', 'o', 'y', 'g', 'b', 'v',
	}
	for i, p := range program {

		// fixes duplicate letter at same position
		if i > 0 && rune(program[i-1]) == p {
			steps += 1
		} else if i == 0 && rune(program[0]) == p {
			// always makes sure to jump forward
			steps += 1
		}

		for p != waypoints[steps%len(waypoints)] {
			steps += 1
		}
	}

	return steps
}

func solutionB(program string) (string, int) {
	// steps := 0
	// waypoints := []rune{
	// 	'r', 'o', 'y', 'g', 'b', 'v',
	// }
	// for i, p := range program {

	// 	// // fixes duplicate letter at same position
	// 	// if i > 0 && rune(program[i-1]) == p {
	// 	// 	steps += 1
	// 	// } else if i == 0 && rune(program[0]) == p {
	// 	// 	// always makes sure to jump forward
	// 	// 	steps += 1
	// 	// }

	// 	// for p != waypoints[steps%len(waypoints)] {
	// 	// 	steps += 1
	// 	// }
	// }

	return "", 0
}

func main() {
	program := "yybboovybrybvvroyorobrbvyyvyobvbyooyryoybbbyyborybobrbyoyovbbrvybovybvroyyobbvrobbrovryvvbovybrvobbyyybovbyyyoyrobrroryrboboyrvyrbroyyvooroyooobyboovrbbbbbovobbyroobrovyrvyrybobyybyybvovooovyvrorbvbvbyoyvbovrooyvvyovyyvrbvvyboyrbrvbrovbovrbvvoooryyvvoooybyyvrryroybbbbovvrrbvboobvobvvvvooobvbyrovovboooyorrbvrvoooybyyvoovobbyvooybybbovrobbvrbboyybvbobvvyvvbrbybobybbrvvbbvbvyoobovvyboboyobboovoooboyoobbvobbbybbooyyovyyvovbvoyvrooyorobrbobboyobrybrooovyyrrboovbbbvryyorboyyyboyybbvbbvvrbrobyoooyovooyybooooybvobbbobvoyyrrobybvbybboybybybyyobovyorbobbvvvvbvrvvoyovovobvvoobyryrrvyybyvoyooyyoboyyvyoobvrrrvrybbrbbvbbyyvoyooyvobvbrvbobryrvobvvvooyvoryybbbbyroryoooybbvbrvrbvooroyoboobyvobvvvyybyvoroobyoyboooybrorbrbrrvbvoybrvovooyyoobbvbvvbvoovvbyborvovborbbbbbrbvbybovyyryvobrbyvyvbvryvrboybororobybybbbooybvbbvboyrbbbryboyvvybvbvyvvovybyyoyrrbrbvryovvbybovvobbvoyoobyoyvoyoybbybvbybyyobyorvvobybovvyvbroyororbybvvbyrbboyrovoyobbbb"
	log.Printf("answer 1: %d\n", solutionA(program))

	prog, dist := solutionB(program)
	log.Printf("answer 2: %s %d\n", prog, dist)
}
