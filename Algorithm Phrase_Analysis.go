Algorithm Phrase_Analysis
Variables
    length : Integer
    word_count : Integer
    vowel_count : Integer

Begin
    length := 0
    word_count := 0
    vowel_count := 0

    Print("Enter your sentence character by character (end with a period):")

    Repeat
        length := length + 1
        If (LastReadChar() = 'a' OR LastReadChar() = 'e' OR LastReadChar() = 'i' OR 
            LastReadChar() = 'o' OR LastReadChar() = 'u' OR LastReadChar() = 'y' OR
            LastReadChar() = 'A' OR LastReadChar() = 'E' OR LastReadChar() = 'I' OR 
            LastReadChar() = 'O' OR LastReadChar() = 'U' OR LastReadChar() = 'Y') Then
            vowel_count := vowel_count + 1
        EndIf
        If (LastReadChar() = ' ' OR LastReadChar() = '.') Then
            word_count := word_count + 1
        EndIf

    Until (LastReadChar() = '.') 
    Print("The length of the sentence is: ", length)
    Print("The number of words is: ", word_count)
    Print("The number of vowels is: ", vowel_count)
End