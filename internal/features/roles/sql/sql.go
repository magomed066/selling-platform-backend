package rolesSql

var GetRoleByNameSql = `
	SELECT id, name 
	FROM roles 
	WHERE name = $1
`
