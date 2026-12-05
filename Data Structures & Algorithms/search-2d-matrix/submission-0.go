/*
start: 11:09am
idea: binary search
t:O(log(n*m)) s: O(1)
end: 11:26am
*/

func searchMatrix(matrix [][]int, target int) bool {
	n := len(matrix)
	if n == 0 {
		return false
	}
	m := len(matrix[0])
	
	l, r := 0, (n*m)-1
	for l <= r {
		mid := (l+r)/2
		row := mid/m
		col := mid%m

		cell := matrix[row][col]
		// fmt.Println(l, r, mid)
		// fmt.Println(row, col, cell)
		if cell == target {
			return true
		} else if cell < target {
			l = mid + 1
		} else if cell > target {
			r = mid - 1
		}
	}

	return false
}
