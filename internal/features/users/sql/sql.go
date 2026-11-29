package usersSql

var CreateUserSql = `
	INSERT INTO users (first_name, last_name, middle_name, email, phone, password, role_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	RETURNING id, created_at, updated_at
`

var LoginUserSql = `
	SELECT first_name, last_name, middle_name, email, password, phone, created_at, created_at
	FROM users
	WHERE email = $1
`
