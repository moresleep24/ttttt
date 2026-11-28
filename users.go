package main

import (
	"html/template"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
)

// User 对应 users 表的一行数据。
type User struct {
	ID        int64
	Username  string
	Email     string
	Age       int
	CreatedAt string
}

// addUserForm 保存新增表单的输入，用于校验失败时回填。
type addUserForm struct {
	Username string
	Email    string
	Age      string
}

type pageData struct {
	Users []User
	Count int
	Error string
	Form  addUserForm
}

var usersTmpl = template.Must(template.New("users").Parse(usersPage))

func usersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	renderUsersPage(w, r, http.StatusOK, addUserForm{}, "")
}

func saveUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	form := addUserForm{
		Username: strings.TrimSpace(r.PostFormValue("username")),
		Email:    strings.TrimSpace(r.PostFormValue("email")),
		Age:      strings.TrimSpace(r.PostFormValue("age")),
	}

	if msg := validateUserForm(form); msg != "" {
		renderUsersPage(w, r, http.StatusUnprocessableEntity, form, msg)
		return
	}

	age, _ := strconv.Atoi(form.Age) // 已经校验过，这里不会出错
	if _, err := db.ExecContext(r.Context(),
		`INSERT INTO users (username, email, age) VALUES (?, ?, ?)`,
		form.Username, form.Email, age); err != nil {
		log.Printf("insert user: %v", err)

		switch {
		case strings.Contains(err.Error(), "UNIQUE constraint failed: users.username"):
			renderUsersPage(w, r, http.StatusConflict, form, "用户名已存在，请换一个")
		case strings.Contains(err.Error(), "UNIQUE constraint failed: users.email"):
			renderUsersPage(w, r, http.StatusConflict, form, "邮箱已被使用，请换一个")
		default:
			renderUsersPage(w, r, http.StatusInternalServerError, form, "新增失败，请稍后重试")
		}
		return
	}

	// PRG：新增成功后重定向到 GET /user，刷新页面会重新查询
	http.Redirect(w, r, "/user", http.StatusSeeOther)
}

func deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(strings.TrimSpace(r.PostFormValue("id")), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	res, err := db.ExecContext(r.Context(), `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		log.Printf("delete user %d: %v", id, err)
		http.Error(w, "delete user failed", http.StatusInternalServerError)
		return
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		log.Printf("delete user %d: not found", id)
	}

	// PRG：删除后重定向，页面重新查询
	http.Redirect(w, r, "/user", http.StatusSeeOther)
}

func validateUserForm(f addUserForm) string {
	switch {
	case f.Username == "":
		return "用户名不能为空"
	case len([]rune(f.Username)) > 50:
		return "用户名不能超过 50 个字符"
	case f.Email == "":
		return "邮箱不能为空"
	}

	addr, err := mail.ParseAddress(f.Email)
	if err != nil || addr.Address != f.Email {
		return "邮箱格式不正确"
	}

	age, err := strconv.Atoi(f.Age)
	if err != nil {
		return "年龄必须是整数"
	}
	if age < 0 || age > 150 {
		return "年龄需在 0–150 之间"
	}
	return ""
}

// renderUsersPage 重新查询用户并渲染页面；status 用于错误场景。
func renderUsersPage(w http.ResponseWriter, r *http.Request, status int, form addUserForm, errMsg string) {
	rows, err := db.QueryContext(r.Context(),
		`SELECT id, username, email, age, created_at FROM users ORDER BY id`)
	if err != nil {
		log.Printf("query users: %v", err)
		http.Error(w, "query users failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := make([]User, 0, 16)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Age, &u.CreatedAt); err != nil {
			log.Printf("scan user: %v", err)
			http.Error(w, "scan user failed", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		log.Printf("iterate users: %v", err)
		http.Error(w, "read users failed", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Users: users,
		Count: len(users),
		Error: errMsg,
		Form:  form,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := usersTmpl.Execute(w, data); err != nil {
		log.Printf("render users page: %v", err)
	}
}

const usersPage = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>用户列表</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0;
    padding: 40px 24px;
    font-family: system-ui, -apple-system, "Segoe UI", "Microsoft YaHei", sans-serif;
    background: #f3f5f8;
    color: #1f2937;
  }
  .card {
    max-width: 960px;
    margin: 0 auto;
    background: #fff;
    border-radius: 12px;
    box-shadow: 0 1px 2px rgba(0,0,0,.04), 0 8px 24px rgba(0,0,0,.06);
    overflow: hidden;
  }
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 20px 24px;
    border-bottom: 1px solid #eef0f4;
  }
  h1 { margin: 0; font-size: 20px; font-weight: 600; }
  .count {
    font-size: 13px;
    color: #4b5563;
    background: #eef2ff;
    border-radius: 999px;
    padding: 4px 10px;
    white-space: nowrap;
  }
  .add {
    padding: 16px 24px;
    border-bottom: 1px solid #eef0f4;
    background: #fafbfc;
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    gap: 12px;
  }
  .add label {
    display: flex;
    flex-direction: column;
    gap: 6px;
    font-size: 12px;
    color: #6b7280;
  }
  .add label.grow { flex: 1 1 160px; }
  .add input {
    height: 36px;
    padding: 0 10px;
    font-size: 14px;
    color: #1f2937;
    background: #fff;
    border: 1px solid #d7dce3;
    border-radius: 8px;
    outline: none;
    min-width: 0;
  }
  .add input:focus { border-color: #6366f1; box-shadow: 0 0 0 3px rgba(99,102,241,.15); }
  .add button {
    height: 36px;
    padding: 0 18px;
    font-size: 14px;
    font-weight: 500;
    color: #fff;
    background: #4f46e5;
    border: 0;
    border-radius: 8px;
    cursor: pointer;
  }
  .add button:hover { background: #4338ca; }
  .error {
    flex-basis: 100%;
    margin: 0;
    padding: 8px 12px;
    font-size: 13px;
    color: #b91c1c;
    background: #fef2f2;
    border: 1px solid #fecaca;
    border-radius: 8px;
  }
  table { width: 100%; border-collapse: collapse; font-size: 14px; }
  th, td { padding: 12px 24px; text-align: left; }
  th {
    background: #fff;
    color: #6b7280;
    font-weight: 500;
    font-size: 12px;
    letter-spacing: .04em;
    text-transform: uppercase;
    border-bottom: 1px solid #eef0f4;
  }
  tbody tr + tr td { border-top: 1px solid #f3f4f6; }
  tbody tr:hover { background: #f9fafb; }
  .muted { color: #6b7280; }
  .row-actions form { margin: 0; display: inline; }
  .del {
    height: 28px;
    padding: 0 12px;
    font-size: 12px;
    color: #b91c1c;
    background: #fff;
    border: 1px solid #f3c1c1;
    border-radius: 6px;
    cursor: pointer;
  }
  .del:hover { background: #fef2f2; border-color: #fca5a5; }
  .empty { padding: 48px 24px; text-align: center; color: #9ca3af; }
  @media (max-width: 640px) {
    body { padding: 16px 8px; }
    th, td { padding: 10px 12px; }
    .col-email { display: none; }
    .add { flex-direction: column; align-items: stretch; }
  }
</style>
</head>
<body>
  <div class="card">
    <div class="head">
      <h1>用户列表</h1>
      <span class="count">共 {{.Count}} 条</span>
    </div>

    <form class="add" method="post" action="/save">
      <label class="grow">用户名
        <input name="username" value="{{.Form.Username}}" maxlength="50" required autocomplete="off">
      </label>
      <label class="grow">邮箱
        <input type="email" name="email" value="{{.Form.Email}}" required autocomplete="off">
      </label>
      <label>年龄
        <input type="number" name="age" value="{{.Form.Age}}" min="0" max="150" required>
      </label>
      <button type="submit">新增用户</button>
      {{if .Error}}<p class="error">{{.Error}}</p>{{end}}
    </form>

    {{if .Users}}
    <table>
      <thead>
        <tr>
          <th>ID</th>
          <th>用户名</th>
          <th class="col-email">邮箱</th>
          <th>年龄</th>
          <th>创建时间</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        {{range .Users}}
        <tr>
          <td class="muted">{{.ID}}</td>
          <td>{{.Username}}</td>
          <td class="col-email muted">{{.Email}}</td>
          <td>{{.Age}}</td>
          <td class="muted">{{.CreatedAt}}</td>
          <td class="row-actions">
            <form method="post" action="/delete" onsubmit="return confirm('确定删除该用户？');">
              <input type="hidden" name="id" value="{{.ID}}">
              <button class="del" type="submit">删除</button>
            </form>
          </td>
        </tr>
        {{end}}
      </tbody>
    </table>
    {{else}}
    <div class="empty">暂无用户数据</div>
    {{end}}
  </div>
</body>
</html>
`
