package main

import "fmt"

func climbStairs(n int) int {
	if n <= 2 {
		return n
	}

	dp := make([]int, n+1)
	dp[1] = 1
	dp[2] = 2

	for i := 3; i <= n; i++ {
		dp[i] = dp[i-1] + dp[i-2]
	}

	return dp[n]
}

func main() {
	var n int
	fmt.Print("Digite o número de degraus: ")
	fmt.Scan(&n)

	fmt.Println("Número de maneiras:", climbStairs(n))
}
