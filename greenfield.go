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
	"strconv"
)

/*

curl -s https://api.github.com/graphql \
-H "Authorization: Bearer $GITHUB_TOKEN" \
-H "Content-Type: application/json" \
-d '{"query":"query { user(login: \"panavg03\") \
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

	err := godotenv.Load(".env")
	if err != nil {
		fmt.Printf(`Encountered an error: %v`, err)
	}

	ghtk := os.Getenv("GITHUB_TOKEN")

	query := `query { user(login: "panavg03") {
	                   contributionsCollection(
					   from: "2026-01-01T00:00:00Z",
					   to: "2026-12-24T23:59:59Z")
					   { 
					     contributionCalendar { 
							totalContributions 
						} 
						restrictedContributionsCount
     					 hasAnyRestrictedContributions
					   }
					  } 
					}`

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
	fmt.Printf("\nTotal contributions of %s:  %d", userid, totalContributions)

	return totalContributions

}

func sendWhatsapp() {

}

func main() {
	gid, wid, commits := getData("Prithvi")
	fmt.Println(gid, " ", wid)

	curCommits := getContributions(gid)
	SendMessage := false
	if curCommits > commits {
		SendMessage = true
	}
	if SendMessage {
		sendWhatsapp()
	}

}
