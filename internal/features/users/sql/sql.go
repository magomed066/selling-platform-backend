package usersSql

var CreateUserSql = `
	INSERT INTO users (first_name, last_name, middle_name, email, phone, password, role_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	RETURNING id, created_at, updated_at
`

var LoginUserSql = `
	SELECT users.id, COALESCE(first_name, ''), COALESCE(last_name, ''), COALESCE(middle_name, ''), email, password, COALESCE(phone, ''), created_at, created_at, roles.*
	FROM users
	JOIN roles ON (users.role_id = roles.id)
	WHERE email = $1
`

var GetUserByIDSql = `
	SELECT users.id, COALESCE(first_name, ''), COALESCE(last_name, ''), COALESCE(middle_name, ''), email, COALESCE(phone, ''), created_at, created_at, roles.*
	FROM users
	JOIN roles ON (users.role_id = roles.id)
	WHERE users.id = $1
`

var GetUsersSQL = `
	SELECT
		users.id,
		COALESCE(users.first_name, ''),
		COALESCE(users.last_name, ''),
		COALESCE(users.middle_name, ''),
		COALESCE(users.phone, ''),
		users.email,
		users.created_at,
		users.updated_at,
		roles.id,
		roles.name
	FROM users
	JOIN roles ON users.role_id = roles.id
	ORDER BY users.created_at DESC
`
