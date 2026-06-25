/* 14. Longest Common Prefix
Write a function to find the longest common prefix string amongst an array of strings.
If there is no common prefix, return an empty string "".

Example 1:
Input: strs = ["flower","flow","flight"]
Output: "fl"
Example 2:

Input: strs = ["dog","racecar","car"]
Output: ""
Explanation: There is no common prefix among the input strings.
*/

func longestCommonPrefix(strs []string) string {
	if len(strs) == 1 {
		return strs[0]
	}

	var longestText string
	var currentCommon string
	var commonStorage []string

	// save the longest text
	for _, value := range strs {
		if len(value) > len(longestText) {
			longestText = value
		}
	}

	for index, char := range []rune(longestText) {
		var isMatch bool = true

		for _, item := range strs {
			if index < len(item) {
				var itemChar string = string(item[index])
				if string(char) != itemChar {
					isMatch = false
				}
			} else {
				isMatch = false
			}
		}

		if isMatch {
			currentCommon = currentCommon + string(char)

		} else {
			if len(currentCommon) > 0 && currentCommon[0] == longestText[0] {

				commonStorage = append(commonStorage, currentCommon)
			}
			currentCommon = ""
		}
	}

    // if the prefix match all the word = / need to save it
    if len(currentCommon) > 0 && len(currentCommon) == len(longestText)  {
        commonStorage = append(commonStorage, currentCommon)
    }

	// if no prefix, return empty string
	if len(commonStorage) == 0 {
		return ""
	}


	return commonStorage[0]
}
