package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleStudents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListStudents()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if list == nil {
			list = []Student{}
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var s Student
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, 400, "无效请求数据")
			return
		}
		if s.Nickname == "" || s.Class == "" || s.JoinDate == "" {
			writeError(w, 400, "昵称、班级、加入日期不能为空")
			return
		}
		if !IsValidClass(s.Class) {
			writeError(w, 400, "班级只能是周一班/周三班/周六班/周日班")
			return
		}
		created, err := CreateStudent(s.Nickname, s.Class, s.JoinDate)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, created)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleStudentByID(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodGet:
		s, err := GetStudent(id)
		if err != nil {
			writeError(w, 404, "学员不存在")
			return
		}
		writeJSON(w, 200, s)

	case http.MethodPut:
		var s Student
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, 400, "无效请求数据")
			return
		}
		if !IsValidClass(s.Class) {
			writeError(w, 400, "班级只能是周一班/周三班/周六班/周日班")
			return
		}
		if err := UpdateStudent(id, s.Nickname, s.Class, s.JoinDate); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		s.ID = id
		writeJSON(w, 200, s)

	case http.MethodDelete:
		if err := DeleteStudent(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"message": "已删除"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListSessions()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if list == nil {
			list = []Session{}
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var s Session
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, 400, "无效请求数据")
			return
		}
		if s.Date == "" || s.Topic == "" {
			writeError(w, 400, "日期和主题不能为空")
			return
		}
		created, err := CreateSession(s.Date, s.Topic, s.HomeworkReq)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, created)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleSessionByID(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodGet:
		s, err := GetSession(id)
		if err != nil {
			writeError(w, 404, "课次不存在")
			return
		}
		writeJSON(w, 200, s)

	case http.MethodPut:
		var s Session
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, 400, "无效请求数据")
			return
		}
		if err := UpdateSession(id, s.Date, s.Topic, s.HomeworkReq); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		s.ID = id
		writeJSON(w, 200, s)

	case http.MethodDelete:
		if err := DeleteSession(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"message": "已删除"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleSubmissions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sessionIDStr := r.URL.Query().Get("session_id")
		if sessionIDStr != "" {
			sid, err := strconv.ParseInt(sessionIDStr, 10, 64)
			if err != nil {
				writeError(w, 400, "无效课次ID")
				return
			}
			list, err := ListSubmissions(sid)
			if err != nil {
				writeError(w, 500, err.Error())
				return
			}
			if list == nil {
				list = []Submission{}
			}
			writeJSON(w, 200, list)
			return
		}
		list, err := GetAllSubmissions()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if list == nil {
			list = []Submission{}
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var s Submission
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, 400, "无效请求数据")
			return
		}
		if s.StudentID == 0 || s.SessionID == 0 {
			writeError(w, 400, "学员和课次不能为空")
			return
		}
		student, err := GetStudent(s.StudentID)
		if err != nil {
			writeError(w, 404, "学员不存在")
			return
		}
		created, err := CreateSubmission(s.StudentID, s.SessionID, student.Nickname, s.ImageURL, s.SelfEval)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				writeError(w, 409, "该学员在此课次已提交过作业")
				return
			}
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, created)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleGrades(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sessionIDStr := r.URL.Query().Get("session_id")
		if sessionIDStr == "" {
			writeError(w, 400, "需要 session_id 参数")
			return
		}
		sid, err := strconv.ParseInt(sessionIDStr, 10, 64)
		if err != nil {
			writeError(w, 400, "无效课次ID")
			return
		}
		list, err := ListGrades(sid)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if list == nil {
			list = []Grade{}
		}
		writeJSON(w, 200, list)

	case http.MethodPost:
		var g Grade
		if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
			writeError(w, 400, "无效请求数据")
			return
		}
		if g.StudentID == 0 || g.SessionID == 0 {
			writeError(w, 400, "学员和课次不能为空")
			return
		}
		if g.FormScore < 1 || g.FormScore > 5 || g.GlazeScore < 1 || g.GlazeScore > 5 || g.CraftScore < 1 || g.CraftScore > 5 {
			writeError(w, 400, "造型、釉色、工艺评分均必须为1到5的整数")
			return
		}
		created, err := CreateGrade(g.StudentID, g.SessionID, g.FormScore, g.GlazeScore, g.CraftScore, g.Comment)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				writeError(w, 409, "该学员在此课次已评过分数")
				return
			}
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, created)

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleStudentHistory(w http.ResponseWriter, r *http.Request, id int64) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	history, err := GetStudentHistory(id)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	if history == nil {
		history = []StudentHistoryItem{}
	}
	avg, _ := GetStudentAvgScore(id)
	if avg == nil {
		avg = &StudentAvgScore{}
	}
	writeJSON(w, 200, map[string]interface{}{
		"history":     history,
		"avg_scores":  avg,
	})
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/students", func(w http.ResponseWriter, r *http.Request) {
		handleStudents(w, r)
	})
	mux.HandleFunc("/api/students/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/students/")
		if path == "history" {
			q := r.URL.Query()
			idStr := q.Get("id")
			if idStr == "" {
				writeError(w, 400, "需要 id 参数")
				return
			}
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err != nil {
				writeError(w, 400, "无效学员ID")
				return
			}
			handleStudentHistory(w, r, id)
			return
		}
		id, err := strconv.ParseInt(path, 10, 64)
		if err != nil {
			writeError(w, 400, "无效学员ID")
			return
		}
		handleStudentByID(w, r, id)
	})
	mux.HandleFunc("/api/sessions", func(w http.ResponseWriter, r *http.Request) {
		handleSessions(w, r)
	})
	mux.HandleFunc("/api/sessions/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
		id, err := strconv.ParseInt(path, 10, 64)
		if err != nil {
			writeError(w, 400, "无效课次ID")
			return
		}
		handleSessionByID(w, r, id)
	})
	mux.HandleFunc("/api/submissions", func(w http.ResponseWriter, r *http.Request) {
		handleSubmissions(w, r)
	})
	mux.HandleFunc("/api/grades", func(w http.ResponseWriter, r *http.Request) {
		handleGrades(w, r)
	})
}

func StartServer(port int) error {
	mux := http.NewServeMux()
	RegisterRoutes(mux)

	fs := http.FileServer(http.Dir("./static"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fs.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("手工陶瓷课堂管理系统启动在 http://localhost%s\n", addr)
	return http.ListenAndServe(addr, mux)
}
