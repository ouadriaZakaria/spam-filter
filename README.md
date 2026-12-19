# Spam Filter (Go)

A spam classifier written from scratch in Go using a **Naive Bayes** model over a **bag-of-words** representation. No external dependencies.

## How it works
1. **Tokenization**: each email is split on whitespace and uppercased.
2. **Training**: word frequencies are counted separately for ham and spam across `enron1` to `enron5`.
3. **Frequency threshold**: words with a combined count below `THRESHOLD` (200) are ignored, which removes noise and rare tokens.
4. **Classification**: for each email, the log-posterior is computed for both classes (log-probabilities avoid numeric underflow):

   `log P(class | email) = Σ log P(word | class) + log P(class) − Σ log P(word)`

   The class with the higher score wins.
5. **Evaluation**: the model is tested on the unseen `enron6` ham and spam folders.

## Dataset
[Enron-Spam](https://www.cs.cmu.edu/~enron/) (preprocessed): training on `enron1` to `enron5`, testing on `enron6` (1500 ham, 4500 spam).

```
.
├── main.go
├── enron1/ ... enron6/
│   ├── ham/
│   └── spam/
```

## Usage
```bash
go run main.go
```

Output:
```
Training...
Counting...
Classifying...
 Classifying ham...
   spamCount == 323
   hamCount == 1177
 Classifying spam...
   spamCount == 4333
   hamCount == 167
```

## Results (enron6)
| Metric | Value |
|---|---|
| Overall accuracy | **91.83%** |
| Spam recall | 96.29% |
| Ham recall | 78.47% |
| Spam precision | 93.06% |
| Spam F1-score | 94.65% |

## Possible improvements
- Add Laplace (additive) smoothing instead of skipping unseen words
- Strip headers and HTML, and remove stopwords
- Tune `THRESHOLD` and the spam/ham decision margin to reduce false positives
- Add a CLI mode to classify a single email or text

## Author
[Mohamed Zakaria](https://github.com/ouadriaZakaria)
