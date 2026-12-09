# [b]Quiz*
A simple TUI study tool I made because Quizlet is lowkey dookie buns now. The app will continue quizzing you until you've correctly answered every question in your [question set(s)](#creating-a-question-set) correctly **3 times in a row**.

<img width="1480" height="891" alt="image" src="https://github.com/user-attachments/assets/2e5e9f24-8f84-4b91-8ee6-0cfad501728c" />

> **name subject to change*

## Usage
### Creating a Question Set
Before you start studying, it might be useful to first create a question set! To do so, simply create a file (`.bqz` extension is preferred, but any will work) and follow the question format below:
```md
! Question 1
- Option A
- Option B
X Option C (correct)
- Option D

! Question 2 (choose 2)
X Option A (partial)
- Option B
- Option C
X Option D (partial)

? Question 3 (multiple answers*)
X Option A (correct)
- Option B
X Option C (correct)
- Option D
```
> **multiple answer questions (denoted by `?`) will flag as correct if **either** or **both** answers are chosen*

### Running
After you've created a question set, simply run `bQuiz` in your shell of choice, and pass the question set file (`.bqz`) as an argument:
#### Windows:
```sh
./bQuiz.exe "C:\path\to\QuestionSetFile.bqz"
```
#### Linux:
```sh
 ./bQuiz "./path/to/question_set_file.bqz"
 ```

> [!TIP]
> **Want to study multiple question sets in bulk?**
> 
> Just pass them as additional arguments (*you can even pass directories*)!
> #### Windows:
> ```sh
> ./bQuiz.exe "C:\path\to\QuestionSetA.bqz" "C:\path\to\QuestionSetB.bqz" "C:\path\to\AnotherQuizFolder\" ...
> ```
> #### Linux:
> ```sh
> ./bQuiz "./path/to/question_set_a.bqz" "./path/to/question_set_b.bqz" "./path/to/another_quiz_folder/"
> ```
---
> *Built by boron; made by humans. **always**.*
