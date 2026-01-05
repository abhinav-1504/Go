package main

import (
	"fmt"
)

func main() {
	// var nums []int
	// fmt.Println(nums)
	// fmt.Println(nums == nil)
	// fmt.Println(len(nums))

	// var nums = make([]int, 2, 5)
	// fmt.Println(nums)

	// nums = append(nums, 2)
	// nums = append(nums, 3)
	// nums = append(nums, 4)
	// nums = append(nums, 5)

	// fmt.Println(len(nums))
	// fmt.Println(cap(nums))
	// fmt.Println(nums)

	// nums := []int{}
	// fmt.Println(nums)

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 4)
	// var nums2 = make([]int, len(nums))
	// //copy func
	// copy(nums2, nums)
	// fmt.Println(nums, nums2)

	// slice operator
	// var nums = []int{1, 2, 3, 4, 5}
	// fmt.Println(nums[0:3])
	// fmt.Println(nums[:4])
	// fmt.Println(nums[0:])

	// var nums = []int{1, 2, 3}
	// var nums1 = []int{1, 2, 3}
	// fmt.Println(slices.Equal(nums, nums1))

	var nums = [][]int{{1, 2}, {3, 4, 5}}
	fmt.Println(nums)

}
