package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("POMODORO TIMER  ⏳")
	fmt.Println("---------------")

	workDuration := 25 * time.Minute
	breakDuration := 5 * time.Minute

	startTimer("Work", workDuration)
	startTimer("Break", breakDuration)

	fmt.Println("Pomodoro cycle complete ✅")

}

func startTimer(label string, duration time.Duration) {
	fmt.Printf("%s for %v minutes...\n", label, duration)

	for remaining := duration; remaining > 0; remaining -= time.Minute {
		fmt.Printf("\r%s timer left: %v \n", label, remaining)
		time.Sleep(time.Minute)
	}

	fmt.Printf("\n%s timer finished!\n", label)
}
