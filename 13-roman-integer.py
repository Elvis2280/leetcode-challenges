class Solution:
    def romanToInt(self, s: str) -> int:
        roman_map = {"I": 1, "V": 5, "X": 10, "L": 50, "C": 100, "D": 500, "M": 1000}
        final_result = 0
        list_letters = list(s)
        total_letters = len(list_letters)
        omit_nextvalue = False

        def get_valuebyletter(roman_letter: str):
            return roman_map[roman_letter]

        print(list_letters)
        for index, letter in enumerate(list_letters):
            next_val = 0
            current_val = get_valuebyletter(letter)

            if omit_nextvalue:
                omit_nextvalue = False
                continue

            if index + 1 < total_letters:
                next_val = get_valuebyletter(list_letters[index + 1])

            if next_val > current_val:
                omit_nextvalue = True
                final_result = final_result + (next_val - current_val)
                continue

            final_result = final_result = final_result + current_val

        return final_result
