class Solution:
    def threeSum(self, nums: List[int]) -> List[List[int]]:
        three_sums = []
        nums.sort()

        for i, e in enumerate(nums):
            if i > 0 and e == nums[i - 1]:
                continue

            l, r = i + 1, len(nums) - 1

            while l < r:
                sum = e + nums[l] + nums[r]
                
                if sum == 0:
                    three_sums.append([e, nums[l], nums[r]])
                    l += 1
                    while nums[l] == nums[l - 1] and l < r:
                        l += 1
                elif sum > 0:
                    r -= 1
                else:
                    l += 1

        return three_sums