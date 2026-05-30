package main

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Student struct {
	ID        int64  `json:"id"`
	Nickname  string `json:"nickname"`
	Class     string `json:"class"`
	JoinDate  string `json:"join_date"`
}

type Session struct {
	ID          int64  `json:"id"`
	Date        string `json:"date"`
	Topic       string `json:"topic"`
	HomeworkReq string `json:"homework_req"`
}

type Submission struct {
	ID              int64  `json:"id"`
	StudentID       int64  `json:"student_id"`
	StudentNickname string `json:"student_nickname"`
	SessionID       int64  `json:"session_id"`
	ImageURL        string `json:"image_url"`
	SelfEval        string `json:"self_eval"`
	CreatedAt       string `json:"created_at"`
	SessionDate     string `json:"session_date,omitempty"`
	SessionTopic    string `json:"session_topic,omitempty"`
}

type Grade struct {
	ID          int64  `json:"id"`
	StudentID   int64  `json:"student_id"`
	SessionID   int64  `json:"session_id"`
	FormScore   int    `json:"form_score"`
	GlazeScore  int    `json:"glaze_score"`
	CraftScore  int    `json:"craft_score"`
	Comment     string `json:"comment"`
	CreatedAt   string `json:"created_at"`
	StudentName string `json:"student_nickname,omitempty"`
}

type StudentHistoryItem struct {
	SessionID    int64  `json:"session_id"`
	SessionDate  string `json:"session_date"`
	SessionTopic string `json:"session_topic"`
	ImageURL     string `json:"image_url"`
	SelfEval     string `json:"self_eval"`
	FormScore    int    `json:"form_score"`
	GlazeScore   int    `json:"glaze_score"`
	CraftScore   int    `json:"craft_score"`
	AvgScore     float64 `json:"avg_score"`
	Comment      string `json:"comment"`
}

type StudentAvgScore struct {
	AvgForm  float64 `json:"avg_form"`
	AvgGlaze float64 `json:"avg_glaze"`
	AvgCraft float64 `json:"avg_craft"`
	AvgTotal float64 `json:"avg_total"`
}

var db *sql.DB

var ValidClasses = map[string]bool{"周一班": true, "周三班": true, "周六班": true, "周日班": true}

func IsValidClass(class string) bool {
	return ValidClasses[class]
}

func InitDB(path string) error {
	var err error
	db, err = sql.Open("sqlite3", path)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		class TEXT NOT NULL CHECK(class IN ('周一班','周三班','周六班','周日班')),
		join_date TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL,
		topic TEXT NOT NULL,
		homework_req TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE IF NOT EXISTS submissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		student_nickname TEXT NOT NULL,
		session_id INTEGER NOT NULL,
		image_url TEXT NOT NULL DEFAULT '',
		self_eval TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT '',
		UNIQUE(session_id, student_nickname),
		FOREIGN KEY(student_id) REFERENCES students(id),
		FOREIGN KEY(session_id) REFERENCES sessions(id)
	);
	CREATE TABLE IF NOT EXISTS grades (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		session_id INTEGER NOT NULL,
		form_score INTEGER NOT NULL CHECK(form_score BETWEEN 1 AND 5),
		glaze_score INTEGER NOT NULL CHECK(glaze_score BETWEEN 1 AND 5),
		craft_score INTEGER NOT NULL CHECK(craft_score BETWEEN 1 AND 5),
		comment TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT '',
		UNIQUE(student_id, session_id),
		FOREIGN KEY(student_id) REFERENCES students(id),
		FOREIGN KEY(session_id) REFERENCES sessions(id)
	);
	`
	_, err = db.Exec(schema)
	return err
}

func CreateStudent(nickname, class, joinDate string) (*Student, error) {
	res, err := db.Exec("INSERT INTO students(nickname, class, join_date) VALUES(?,?,?)", nickname, class, joinDate)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Student{ID: id, Nickname: nickname, Class: class, JoinDate: joinDate}, nil
}

func ListStudents() ([]Student, error) {
	rows, err := db.Query("SELECT id, nickname, class, join_date FROM students ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Nickname, &s.Class, &s.JoinDate); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func GetStudent(id int64) (*Student, error) {
	var s Student
	err := db.QueryRow("SELECT id, nickname, class, join_date FROM students WHERE id=?", id).Scan(&s.ID, &s.Nickname, &s.Class, &s.JoinDate)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func UpdateStudent(id int64, nickname, class, joinDate string) error {
	_, err := db.Exec("UPDATE students SET nickname=?, class=?, join_date=? WHERE id=?", nickname, class, joinDate, id)
	return err
}

func DeleteStudent(id int64) error {
	_, err := db.Exec("DELETE FROM students WHERE id=?", id)
	return err
}

func CreateSession(date, topic, homeworkReq string) (*Session, error) {
	res, err := db.Exec("INSERT INTO sessions(date, topic, homework_req) VALUES(?,?,?)", date, topic, homeworkReq)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Session{ID: id, Date: date, Topic: topic, HomeworkReq: homeworkReq}, nil
}

func ListSessions() ([]Session, error) {
	rows, err := db.Query("SELECT id, date, topic, homework_req FROM sessions ORDER BY date DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Session
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.Date, &s.Topic, &s.HomeworkReq); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func GetSession(id int64) (*Session, error) {
	var s Session
	err := db.QueryRow("SELECT id, date, topic, homework_req FROM sessions WHERE id=?", id).Scan(&s.ID, &s.Date, &s.Topic, &s.HomeworkReq)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func UpdateSession(id int64, date, topic, homeworkReq string) error {
	_, err := db.Exec("UPDATE sessions SET date=?, topic=?, homework_req=? WHERE id=?", date, topic, homeworkReq, id)
	return err
}

func DeleteSession(id int64) error {
	_, err := db.Exec("DELETE FROM sessions WHERE id=?", id)
	return err
}

func CreateSubmission(studentID, sessionID int64, studentNickname, imageURL, selfEval string) (*Submission, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := db.Exec("INSERT INTO submissions(student_id, student_nickname, session_id, image_url, self_eval, created_at) VALUES(?,?,?,?,?,?)", studentID, studentNickname, sessionID, imageURL, selfEval, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Submission{ID: id, StudentID: studentID, StudentNickname: studentNickname, SessionID: sessionID, ImageURL: imageURL, SelfEval: selfEval, CreatedAt: now}, nil
}

func ListSubmissions(sessionID int64) ([]Submission, error) {
	rows, err := db.Query(
		"SELECT s.id, s.student_id, s.student_nickname, s.session_id, s.image_url, s.self_eval, s.created_at, ss.date, ss.topic "+
			"FROM submissions s JOIN sessions ss ON s.session_id=ss.id "+
			"WHERE s.session_id=? ORDER BY s.id", sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Submission
	for rows.Next() {
		var s Submission
		if err := rows.Scan(&s.ID, &s.StudentID, &s.StudentNickname, &s.SessionID, &s.ImageURL, &s.SelfEval, &s.CreatedAt, &s.SessionDate, &s.SessionTopic); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func GetAllSubmissions() ([]Submission, error) {
	rows, err := db.Query(
		"SELECT s.id, s.student_id, s.student_nickname, s.session_id, s.image_url, s.self_eval, s.created_at, ss.date, ss.topic "+
			"FROM submissions s JOIN sessions ss ON s.session_id=ss.id "+
			"ORDER BY ss.date DESC, s.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Submission
	for rows.Next() {
		var s Submission
		if err := rows.Scan(&s.ID, &s.StudentID, &s.StudentNickname, &s.SessionID, &s.ImageURL, &s.SelfEval, &s.CreatedAt, &s.SessionDate, &s.SessionTopic); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func CreateGrade(studentID, sessionID int64, formScore, glazeScore, craftScore int, comment string) (*Grade, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := db.Exec("INSERT INTO grades(student_id, session_id, form_score, glaze_score, craft_score, comment, created_at) VALUES(?,?,?,?,?,?,?)",
		studentID, sessionID, formScore, glazeScore, craftScore, comment, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Grade{ID: id, StudentID: studentID, SessionID: sessionID, FormScore: formScore, GlazeScore: glazeScore, CraftScore: craftScore, Comment: comment, CreatedAt: now}, nil
}

func ListGrades(sessionID int64) ([]Grade, error) {
	rows, err := db.Query(
		"SELECT g.id, g.student_id, g.session_id, g.form_score, g.glaze_score, g.craft_score, g.comment, g.created_at, st.nickname "+
			"FROM grades g JOIN students st ON g.student_id=st.id WHERE g.session_id=? ORDER BY g.id", sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Grade
	for rows.Next() {
		var g Grade
		if err := rows.Scan(&g.ID, &g.StudentID, &g.SessionID, &g.FormScore, &g.GlazeScore, &g.CraftScore, &g.Comment, &g.CreatedAt, &g.StudentName); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, nil
}

func GetStudentHistory(studentID int64) ([]StudentHistoryItem, error) {
	rows, err := db.Query(
		`SELECT ss.id, ss.date, ss.topic,
			COALESCE(s.image_url,''), COALESCE(s.self_eval,''),
			COALESCE(g.form_score,0), COALESCE(g.glaze_score,0), COALESCE(g.craft_score,0),
			CASE WHEN g.form_score IS NOT NULL THEN ROUND((g.form_score+g.glaze_score+g.craft_score)/3.0,2) ELSE 0 END,
			COALESCE(g.comment,'')
		FROM sessions ss
		LEFT JOIN submissions s ON s.session_id=ss.id AND s.student_id=?
		LEFT JOIN grades g ON g.session_id=ss.id AND g.student_id=?
		ORDER BY ss.date DESC`, studentID, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []StudentHistoryItem
	for rows.Next() {
		var h StudentHistoryItem
		if err := rows.Scan(&h.SessionID, &h.SessionDate, &h.SessionTopic, &h.ImageURL, &h.SelfEval,
			&h.FormScore, &h.GlazeScore, &h.CraftScore, &h.AvgScore, &h.Comment); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, nil
}

func GetStudentAvgScore(studentID int64) (*StudentAvgScore, error) {
	var avg StudentAvgScore
	err := db.QueryRow(
		`SELECT COALESCE(ROUND(AVG(form_score),2),0),
			COALESCE(ROUND(AVG(glaze_score),2),0),
			COALESCE(ROUND(AVG(craft_score),2),0),
			COALESCE(ROUND(AVG((form_score+glaze_score+craft_score)/3.0),2),0)
		FROM grades WHERE student_id=?`, studentID).Scan(&avg.AvgForm, &avg.AvgGlaze, &avg.AvgCraft, &avg.AvgTotal)
	if err != nil {
		return nil, err
	}
	return &avg, nil
}
