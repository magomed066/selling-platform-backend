package usersSql

var CreateUserSql = `
	INSERT INTO users (first_name, last_name, middle_name, email, phone, password)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, created_at, updated_at
`
