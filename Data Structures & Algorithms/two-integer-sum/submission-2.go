import (
	"cmp"
	"slices"
)

func twoSum(nums []int, target int) []int {
	arr:=make([][2]int,len(nums))
	for i,num:=range nums{
		arr[i]=[2]int{num,i}
	}

	slices.SortFunc(arr,func(a,b [2]int)int{
		return cmp.Compare(a[0],b[0])
	})

	i,j:=0,len(nums)-1
	for i<j{
		cur:=arr[i][0]+arr[j][0]
		if cur==target{
			if arr[i][1]<arr[j][1]{
			return []int{arr[i][1],arr[j][1]}
			}else{
				return []int{arr[j][1],arr[i][1]}
			}
		}else if cur < target{
			i++
		}else{
			j--
		}
	}
    return []int{}
}
