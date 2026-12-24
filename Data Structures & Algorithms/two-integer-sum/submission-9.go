func twoSum(nums []int, target int) []int {
   res := make(map[int]int)
   for i, num := range nums {
		t := target - num
		if j, ok := res[t]; ok {
			return []int{j,i}
		}
		res[num] = i
   }
   return nil 
}
