package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sort"
	"time"
)

// --- MODELLER ---

type Statistics struct {
	Played         int `json:"played"`
	Won            int `json:"won"`
	Drawn          int `json:"drawn"`
	Lost           int `json:"lost"`
	GoalsFor       int `json:"goals_for"`
	GoalsAgainst   int `json:"goals_against"`
	GoalDifference int `json:"goal_difference"`
	Points         int `json:"points"`
}

type Team struct {
	ID       int        `json:"id"`
	Name     string     `json:"name"`
	Strength float64    `json:"-"`
	Stats    Statistics `json:"stats"` // Struct Composition
}

type Match struct {
	ID        int    `json:"id"`
	HomeTeam  string `json:"home_team"`
	AwayTeam  string `json:"away_team"`
	HomeScore int    `json:"home_score"`
	AwayScore int    `json:"away_score"`
	IsPlayed  bool   `json:"is_played"`
	Week      int    `json:"week"`
}

// --- EKSİK 1: INTERFACE-BASED DESIGN ---
// Uygulamanın tüm yeteneklerini bir Interface üzerinden tanımlıyoruz.
type LeagueSimulator interface {
	PlayNextWeek() ([]Match, error)
	PlayAll() error
	GetStandings() ([]*Team, map[string]float64)
	EditMatch(matchID, homeScore, awayScore int) error
	Reset()
}

// Interface'i uygulayacak (implement edecek) ana struct
type SuperLeague struct {
	Teams       []*Team
	Fixture     [][]*Match
	CurrentWeek int
}

// Yeni bir lig instance'ı başlatan fonksiyon
func NewSuperLeague() *SuperLeague {
	sl := &SuperLeague{}
	sl.Reset()
	return sl
}

func (sl *SuperLeague) Reset() {
	fb := &Team{ID: 1, Name: "Fenerbahçe", Strength: 1.85}
	gs := &Team{ID: 2, Name: "Galatasaray", Strength: 1.80}
	bjk := &Team{ID: 3, Name: "Beşiktaş", Strength: 1.75}
	ts := &Team{ID: 4, Name: "Trabzonspor", Strength: 1.70}

	sl.Teams = []*Team{fb, gs, bjk, ts}
	sl.CurrentWeek = 0

	sl.Fixture = [][]*Match{
		{{ID: 1, HomeTeam: fb.Name, AwayTeam: gs.Name, Week: 1}, {ID: 2, HomeTeam: bjk.Name, AwayTeam: ts.Name, Week: 1}},
		{{ID: 3, HomeTeam: ts.Name, AwayTeam: fb.Name, Week: 2}, {ID: 4, HomeTeam: gs.Name, AwayTeam: bjk.Name, Week: 2}},
		{{ID: 5, HomeTeam: fb.Name, AwayTeam: bjk.Name, Week: 3}, {ID: 6, HomeTeam: gs.Name, AwayTeam: ts.Name, Week: 3}},
		{{ID: 7, HomeTeam: gs.Name, AwayTeam: fb.Name, Week: 4}, {ID: 8, HomeTeam: ts.Name, AwayTeam: bjk.Name, Week: 4}},
		{{ID: 9, HomeTeam: fb.Name, AwayTeam: ts.Name, Week: 5}, {ID: 10, HomeTeam: bjk.Name, AwayTeam: gs.Name, Week: 5}},
		{{ID: 11, HomeTeam: bjk.Name, AwayTeam: fb.Name, Week: 6}, {ID: 12, HomeTeam: ts.Name, AwayTeam: gs.Name, Week: 6}},
	}
}

func (sl *SuperLeague) getTeamByName(name string) *Team {
	for _, t := range sl.Teams {
		if t.Name == name {
			return t
		}
	}
	return nil
}

func (sl *SuperLeague) applyMatchStats(m *Match) {
	homeTeam := sl.getTeamByName(m.HomeTeam)
	awayTeam := sl.getTeamByName(m.AwayTeam)

	homeTeam.Stats.Played++
	awayTeam.Stats.Played++
	homeTeam.Stats.GoalsFor += m.HomeScore
	homeTeam.Stats.GoalsAgainst += m.AwayScore
	awayTeam.Stats.GoalsFor += m.AwayScore
	awayTeam.Stats.GoalsAgainst += m.HomeScore
	homeTeam.Stats.GoalDifference = homeTeam.Stats.GoalsFor - homeTeam.Stats.GoalsAgainst
	awayTeam.Stats.GoalDifference = awayTeam.Stats.GoalsFor - awayTeam.Stats.GoalsAgainst

	if m.HomeScore > m.AwayScore {
		homeTeam.Stats.Won++
		homeTeam.Stats.Points += 3
		awayTeam.Stats.Lost++
	} else if m.HomeScore < m.AwayScore {
		awayTeam.Stats.Won++
		awayTeam.Stats.Points += 3
		homeTeam.Stats.Lost++
	} else {
		homeTeam.Stats.Drawn++
		awayTeam.Stats.Drawn++
		homeTeam.Stats.Points += 1
		awayTeam.Stats.Points += 1
	}
}

func (sl *SuperLeague) PlayNextWeek() ([]Match, error) {
	if sl.CurrentWeek >= 6 {
		return nil, fmt.Errorf("lig zaten tamamlandı")
	}

	matchesToPlay := sl.Fixture[sl.CurrentWeek]
	var playedMatches []Match

	for _, m := range matchesToPlay {
		homeTeam := sl.getTeamByName(m.HomeTeam)
		awayTeam := sl.getTeamByName(m.AwayTeam)
		
		homePower := homeTeam.Strength + 0.2 + rand.Float64()
		awayPower := awayTeam.Strength + rand.Float64()

		m.HomeScore = int(homePower * float64(rand.Intn(4)))
		m.AwayScore = int(awayPower * float64(rand.Intn(4)))
		m.IsPlayed = true

		sl.applyMatchStats(m)
		playedMatches = append(playedMatches, *m)
	}

	sl.CurrentWeek++
	return playedMatches, nil
}

func (sl *SuperLeague) PlayAll() error {
	if sl.CurrentWeek >= 6 {
		return fmt.Errorf("lig zaten tamamlandı")
	}
	for sl.CurrentWeek < 6 {
		sl.PlayNextWeek()
	}
	return nil
}

// --- EKSİK 2: MAÇ SKORU DÜZENLEME VE TABLOYU YENİDEN HESAPLAMA ---
func (sl *SuperLeague) EditMatch(matchID, homeScore, awayScore int) error {
	matchFound := false
	
	// 1. Maçı bul ve skoru güncelle
	for week := 0; week < sl.CurrentWeek; week++ {
		for _, m := range sl.Fixture[week] {
			if m.ID == matchID {
				m.HomeScore = homeScore
				m.AwayScore = awayScore
				matchFound = true
				break
			}
		}
	}

	if !matchFound {
		return fmt.Errorf("maç bulunamadı veya henüz oynanmadı")
	}

	// 2. Tüm takımların istatistiklerini sıfırla
	for _, t := range sl.Teams {
		t.Stats = Statistics{}
	}

	// 3. Güncel fixture'a göre oynanmış tüm maçları tabloya tekrar işlet
	for week := 0; week < sl.CurrentWeek; week++ {
		for _, m := range sl.Fixture[week] {
			if m.IsPlayed {
				sl.applyMatchStats(m)
			}
		}
	}

	return nil
}

func (sl *SuperLeague) GetStandings() ([]*Team, map[string]float64) {
	sortedTeams := make([]*Team, len(sl.Teams))
	copy(sortedTeams, sl.Teams)
	sort.Slice(sortedTeams, func(i, j int) bool {
		if sortedTeams[i].Stats.Points == sortedTeams[j].Stats.Points {
			return sortedTeams[i].Stats.GoalDifference > sortedTeams[j].Stats.GoalDifference
		}
		return sortedTeams[i].Stats.Points > sortedTeams[j].Stats.Points
	})

	predictions := make(map[string]float64)
	if sl.CurrentWeek >= 4 {
		remainingMatches := 6 - sl.CurrentWeek
		maxPoints := 0
		for _, t := range sl.Teams {
			if t.Stats.Points > maxPoints {
				maxPoints = t.Stats.Points
			}
		}

		var totalWeight float64
		weights := make(map[string]float64)

		for _, t := range sl.Teams {
			if t.Stats.Points+(remainingMatches*3) < maxPoints {
				weights[t.Name] = 0
			} else {
				weight := float64(t.Stats.Points*10) + float64(t.Stats.GoalDifference) + (t.Strength * 20.0)
				if weight < 0 {
					weight = 0.1
				}
				weights[t.Name] = weight
				totalWeight += weight
			}
		}

		for _, t := range sl.Teams {
			if totalWeight > 0 {
				predictions[t.Name] = (weights[t.Name] / totalWeight) * 100
			} else {
				predictions[t.Name] = 0
			}
		}
	}

	return sortedTeams, predictions
}

// --- API HTTP HANDLERS ---

var league LeagueSimulator

func getStandingsHandler(w http.ResponseWriter, r *http.Request) {
	standings, predictions := league.GetStandings()
	
	// sl nesnesine erişmek için type assertion kullanıyoruz (Sadece CurrentWeek için)
	currentWeek := 0
	if sl, ok := league.(*SuperLeague); ok {
		currentWeek = sl.CurrentWeek
	}

	response := map[string]interface{}{
		"current_week": currentWeek,
		"standings":    standings,
		"predictions":  predictions,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func playWeekHandler(w http.ResponseWriter, r *http.Request) {
	matches, err := league.PlayNextWeek()
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"message": "Hafta oynandı", "matches": matches})
}

func playAllHandler(w http.ResponseWriter, r *http.Request) {
	err := league.PlayAll()
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Ligdeki tüm maçlar oynandı!"})
}

func editMatchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, `{"error": "Sadece PUT metodu geçerlidir"}`, http.StatusMethodNotAllowed)
		return
	}

	var reqData struct {
		MatchID   int `json:"match_id"`
		HomeScore int `json:"home_score"`
		AwayScore int `json:"away_score"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		http.Error(w, `{"error": "Geçersiz JSON formatı"}`, http.StatusBadRequest)
		return
	}

	err := league.EditMatch(reqData.MatchID, reqData.HomeScore, reqData.AwayScore)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Maç skoru güncellendi ve tablo yeniden hesaplandı!"})
}

func resetHandler(w http.ResponseWriter, r *http.Request) {
	league.Reset()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Lig sıfırlandı!"})
}

func main() {
	rand.Seed(time.Now().UnixNano())
	league = NewSuperLeague()

	http.HandleFunc("/standings", getStandingsHandler)
	http.HandleFunc("/play-week", playWeekHandler)
	http.HandleFunc("/play-all", playAllHandler)
	http.HandleFunc("/edit-match", editMatchHandler) // YENİ EKLENEN ENDPOINT
	http.HandleFunc("/reset", resetHandler)

	fmt.Println("🚀 Sunucu 8080 portunda çalışıyor...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Sunucu başlatılırken hata oluştu:", err)
	}
}