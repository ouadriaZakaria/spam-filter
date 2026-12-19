package main

import (
	"fmt"
	"os"
	"strings"
	"path/filepath"
	"io/fs"
	"math"
)

//NOTE: with this parameters i get acc = 96,2889 in sapm dir and acc = 78,46667 in ham dir

const THRESHOLD = 200
type Bow map[string]int

// Tokneize func that reforme the mail into a string upper
func tokenize(message string) []string {
	tokens := strings.Fields(message)
	for i := range tokens {
		tokens[i] = strings.ToUpper(tokens[i])
	}
	return tokens
}

// Define func to fix the dp problem
func addFileToBow( filePath string, bow map[string]int) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err;
	}
	for _, token := range tokenize(string(content)) {
		bow[token] += 1
	}

	return nil

}

// Define the func take the path
func addDirToBow(path string, bow Bow) error {
	return filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}
		addFileToBow(path, bow)
		return nil
	})
}

// Func of count
func totalCount(bow Bow) int {
	count := 0
	for w := range bow  {
		f := bow[w]
		if f < THRESHOLD {
			continue
		}
		count += bow[w]
	}
	return count
}

// main function
//You can use %v instead of %(type) like C
// duplicate line with C-c d
// do multiple chnages across multiLine C-x r t
// quering replace with alt shift 5

func classifyFile(ham Bow, hamTotalCount int ,spam Bow , spamTotalCount int ,filePath string) (float64, float64, error) {

	totalDocCount		:= hamTotalCount + spamTotalCount
	// _= totalCount(ham)
	// _= totalCount(spam)

	fileBow			:= Bow{}
	err				:= addFileToBow(filePath,fileBow)
	if err != nil {
		return 0, 0, err
	}
	dp     := 0.0
	hamDp  := 0.0
	spamDp := 0.0
	hamP	:= math.Log( float64(hamTotalCount)/float64(totalDocCount))
	spamP	:= math.Log(float64(spamTotalCount)/float64(totalDocCount))
	for token := range fileBow {
		// p := float64(bow[token])/float64(totalCount)
		n := spam[token] + ham[token]
		if n < THRESHOLD {
			continue
		}
		if spam[token] != 0 {
			spamDp += math.Log(float64(spam[token])/float64(spamTotalCount))
		}
		if ham[token] != 0 {
			hamDp  += math.Log(float64(ham[token])/float64(hamTotalCount))
		}
		if n != 0 {
			dp     += math.Log(float64(n)/float64(totalDocCount))
		}
		// Align regexp to align like those
		// fmt.Printf("hamDp	== %v\n", hamDp)
		// fmt.Printf("spamDp	== %v\n", spamDp)
		// fmt.Printf("hamP	== %v\n", hamP)
		// fmt.Printf("spamP	== %v\n", spamP)
		// fmt.Printf("dp		== %v\n", dp)
	}
	return spamDp + spamP - dp,  hamDp + hamP - dp, nil
}

// Func of classifying directories
func classifyrDir(ham Bow, hamTotalCount int ,spam Bow , spamTotalCount int ,dirPath string) (int, int, error) {
	spamOutcomeCount	:= 0
	hamOutcomeCount	:=0
	err := filepath.WalkDir(dirPath, func(filePath string, d fs.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}
		spamP, hamP, err := classifyFile(ham, hamTotalCount ,spam ,spamTotalCount, filePath)
		if err != nil {
			return err
		}
		if spamP > hamP {
			//fmt.Printf("%v =>SPAM\n", filePath)
			spamOutcomeCount += 1
		} else {
			//fmt.Printf("%v =>HAM\n", filePath)
			hamOutcomeCount += 1
		}
		return nil
	})
	return spamOutcomeCount, hamOutcomeCount, err
}


func main() {
	fmt.Println("Training...");
	ham, 	spam	:= Bow{}, Bow{}
	for i:= 1; i <= 5; i += 1 {
		err := addDirToBow(fmt.Sprintf("./enron%v/ham", i), ham)
		if err != nil {
			panic(err)
		}
		err = addDirToBow(fmt.Sprintf("./enron%v/spam", i), spam)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("Counting...")
	spamTotalCount	:= totalCount(spam)
	hamTotalCount	:= totalCount(ham)
	// fmt.Printf("ham == %v\n", math.Log( float64(hamTotalCount)/float64(totalCount)))
	// fmt.Printf("spam == %v\n", math.Log(float64(spamTotalCount)/float64(totalCount)))
	fmt.Println("Classifying...")
	fmt.Println(" Classifying ham...")
	spamOutcomeCount, hamOutcomeCount, err :=   classifyrDir(ham, hamTotalCount, spam, spamTotalCount, "./enron6/ham")
	if err != nil {
		panic(err)
	}
	fmt.Printf("   spamCount == %v\n", spamOutcomeCount)
	fmt.Printf("   hamCount == %v\n", hamOutcomeCount)
	if err != nil {
		panic(err)
	}

	fmt.Println(" Classifying spam...")
	spamOutcomeCount, hamOutcomeCount, err =  classifyrDir(ham, hamTotalCount, spam, spamTotalCount, "./enron6/spam")
	if err != nil {
		panic(err)
	}
	fmt.Printf("   spamCount == %v\n", spamOutcomeCount)
	fmt.Printf("   hamCount == %v\n", hamOutcomeCount)
	if err != nil {
		panic(err)
	}
}
//intrupt SIGINT with C-c C-k
//put the cursor in the window you want to remove and press C-x 0. Use C-x 1 to keep only the current window, then C-x 2 to get exactly two.
