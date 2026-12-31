package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
)

/*

curl -s https://api.github.com/graphql \
-H "Authorization: Bearer $GITHUB_TOKEN" \
-H "Content-Type: application/json" \
-d '{"query":"query { user(login: \"ID_TO_BE_TRACKED\") \
{ contributionsCollection(from: \"2026-01-01T00:00:00Z\", to: \"2026-12-24T23:59:59Z\") \
 { contributionCalendar { totalContributions } } } }"} | jq

*/

type Response struct {
	Data struct {
		User struct {
			Contributions struct {
				Calendar struct {
					Total int `json:"totalContributions"`
				} `json:"contributionCalendar"`

				RestrictedTotal int  `json:"restrictedContributionsCount"`
				HasRestricted   bool `json:"hasAnyRestrictedContributions"`
			} `json:"contributionsCollection"`
		} `json:"user"`
	} `json:"data"`
}

func getData(user string) (string, string, int) {
	file, err := os.Open("users.csv")

	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	defer file.Close()

	reader := csv.NewReader(file)

	data, err := reader.ReadAll()

	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}
	for ind, rec := range data {
		if ind == 0 {
			continue
		}

		if rec[0] == user {
			tempCommit, _ := strconv.Atoi(rec[3])
			return rec[1], rec[2], tempCommit
		}
	}

	return "", "", -1

}
func getContributions(userid string) int {

	ghtk := os.Getenv("GITHUB_TOKEN")
	from := os.Getenv("FROM")
	to := os.Getenv("TO")

	query := `query { user(login: "%s") {
	                   contributionsCollection(
					   from: "%s",
					   to: "%s")
					   { 
					     contributionCalendar { 
							totalContributions 
						} 
						restrictedContributionsCount
     					 hasAnyRestrictedContributions
					   }
					  } 
					}`
	query = fmt.Sprintf(query, userid, from, to)

	payload := map[string]string{
		"query": query,
	}
	jsonData, err := json.Marshal(payload)

	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	request, err := http.NewRequest(
		"POST",
		"https://api.github.com/graphql",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	request.Header.Set("Authorization", "Bearer "+ghtk)
	request.Header.Set("Content-type", "application/json")

	client := &http.Client{}

	response, err := client.Do(request)

	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	fmt.Println(string(body))

	var output Response

	e := json.Unmarshal(body, &output)
	if e != nil {
		fmt.Printf(`Encountered an error: %v`, e)
	}

	totalContributions := output.Data.User.Contributions.Calendar.Total + output.Data.User.Contributions.RestrictedTotal
	fmt.Printf("\nTotal contributions of %s:  %d\n", userid, totalContributions)

	return totalContributions

}

func Update(userid string, newCommit int) {
	file, err := os.Open("users.csv")
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	reader := csv.NewReader(file)
	data, err := reader.ReadAll()
	file.Close()
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	for idx, rec := range data {
		if rec[1] == userid {
			data[idx][3] = strconv.Itoa(newCommit)
		}
	}
	// File permissions : 0644 if creating a new file
	file, err = os.OpenFile("users.csv", os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}
	writer := csv.NewWriter(file)
	writer.WriteAll(data)
	writer.Flush()
	file.Close()

}

func sendWhatsapp(jid string, message string) error {

	cmd := exec.Command("whatsapp", "send", jid, message)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
		return fmt.Errorf("WhatsApp send did not work %w\n%s", err, output)

	}
	fmt.Println(string(output))
	return nil
}

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}
	target := os.Getenv("TARGET")
	message := os.Getenv("MESSAGE")
	gid, wid, commits := getData(target)

	if gid == "" || wid == "" || commits == -1 {
		fmt.Println("Invalid user data. Aborting.")
		return
	}
	curCommits := getContributions(gid)
	SendMessage := false
	if curCommits > commits {
		SendMessage = true
		Update(gid, curCommits)
	}
	if SendMessage {
		err := sendWhatsapp(wid, message)
		if err != nil {
			fmt.Printf(`Encountered an error: %v`, err)
		}
	}

}
