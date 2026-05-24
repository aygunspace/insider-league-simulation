-- ==========================================
-- INSIDER LEAGUE SIMULATION - SQL SCHEMA
-- ==========================================

-- 1. TAKIMLAR TABLOSU (Teams)
-- Takımların temel bilgilerini ve simülasyon güçlerini tutar.
CREATE TABLE teams (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    strength DECIMAL(3, 2) NOT NULL -- Örn: 1.85
);

-- 2. PUAN DURUMU TABLOSU (Standings)
-- Premier Lig kurallarına uygun istatistikleri tutar.
CREATE TABLE standings (
    team_id INT PRIMARY KEY,
    played INT DEFAULT 0,
    won INT DEFAULT 0,
    drawn INT DEFAULT 0,
    lost INT DEFAULT 0,
    goals_for INT DEFAULT 0,
    goals_against INT DEFAULT 0,
    goal_difference INT DEFAULT 0,
    points INT DEFAULT 0,
    FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE
);

-- 3. MAÇLAR TABLOSU (Matches)
-- Fikstür ve oynanan maçların sonuçlarını tutar.
CREATE TABLE matches (
    id SERIAL PRIMARY KEY,
    week INT NOT NULL,
    home_team_id INT NOT NULL,
    away_team_id INT NOT NULL,
    home_score INT DEFAULT 0,
    away_score INT DEFAULT 0,
    is_played BOOLEAN DEFAULT FALSE,
    FOREIGN KEY (home_team_id) REFERENCES teams(id),
    FOREIGN KEY (away_team_id) REFERENCES teams(id)
);

-- ==========================================
-- ÖRNEK SORGULAR (QUERIES)
-- ==========================================

-- A. TAKIMLARI VE BAŞLANGIÇ İSTATİSTİKLERİNİ EKLEME
INSERT INTO teams (id, name, strength) VALUES 
(1, 'Fenerbahçe', 1.85),
(2, 'Galatasaray', 1.80),
(3, 'Beşiktaş', 1.75),
(4, 'Trabzonspor', 1.70);

INSERT INTO standings (team_id) VALUES (1), (2), (3), (4);

-- B. 1. HAFTA FİKSTÜRÜNÜ OLUŞTURMA
INSERT INTO matches (week, home_team_id, away_team_id) VALUES 
(1, 1, 2), -- Fenerbahçe vs Galatasaray
(1, 3, 4); -- Beşiktaş vs Trabzonspor

-- C. MAÇ SONUCU GÜNCELLEME (Edit Match Result)
UPDATE matches 
SET home_score = 2, away_score = 1, is_played = TRUE 
WHERE id = 1;

-- D. GÜNCEL PUAN DURUMUNU ÇEKME (Sıralı Liste)
-- Bu sorgu takımları puana göre, puan eşitliğinde ise averaja göre sıralar.
SELECT 
    t.name AS Team,
    s.points AS PTS,
    s.played AS P,
    s.won AS W,
    s.drawn AS D,
    s.lost AS L,
    s.goal_difference AS GD
FROM standings s
JOIN teams t ON s.team_id = t.id
ORDER BY 
    s.points DESC, 
    s.goal_difference DESC;