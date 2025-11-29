package main

import "fmt"

func subsetSum(nums []int, target int) bool {
	dp := make([]bool, target+1)
	dp[0] = true

	for _, num := range nums {
		for t := target; t >= num; t-- {
			dp[t] = dp[t] || dp[t-num]
		}
	}

	return dp[target]
}

func main() {
	var n, target int
	fmt.Print("Digite a quantidade de números: ")
	fmt.Scan(&n)

	nums := make([]int, n)
	fmt.Println("Digite os números:")
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}

	fmt.Print("Digite o alvo: ")
	fmt.Scan(&target)

	fmt.Println("Existe subconjunto?", subsetSum(nums, target))
}
