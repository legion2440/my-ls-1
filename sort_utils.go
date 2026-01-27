package main

func sortStrings(a []string) {
	if len(a) < 2 {
		return
	}

	var qsort func(int, int)
	qsort = func(left, right int) {
		i, j := left, right
		pivot := a[(left+right)/2]
		for i <= j {
			for a[i] < pivot {
				i++
			}
			for pivot < a[j] {
				j--
			}
			if i <= j {
				a[i], a[j] = a[j], a[i]
				i++
				j--
			}
		}
		if left < j {
			qsort(left, j)
		}
		if i < right {
			qsort(i, right)
		}
	}

	qsort(0, len(a)-1)
}
