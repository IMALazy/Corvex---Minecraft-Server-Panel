package db

import (
	"database/sql"
	"embed"
	"fmt"
	"strings"
)

//go:embed schema.sql
var schemaFS embed.FS

func Migrate(db *sql.DB) error {
	// Read embedded schema
	content, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}

	// Remove comments before splitting so a leading comment cannot hide the SQL statement below it.
	statements := splitSQL(stripSQLComments(string(content)))

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("exec statement: %w\nStatement: %s", err, stmt)
		}
	}

	if _, err := tx.Exec(`INSERT INTO schema_migrations (version) SELECT 1 WHERE NOT EXISTS (SELECT 1 FROM schema_migrations)`); err != nil {
		return fmt.Errorf("record baseline migration: %w", err)
	}

	return tx.Commit()
}

func stripSQLComments(sql string) string {
	var out strings.Builder
	lines := strings.Split(sql, "\n")
	for _, line := range lines {
		inSingleQuote := false
		for i := 0; i < len(line); i++ {
			switch line[i] {
			case '\'':
				inSingleQuote = !inSingleQuote
			case '-':
				if !inSingleQuote && i+1 < len(line) && line[i+1] == '-' {
					line = line[:i]
					i = len(line)
				}
			}
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return out.String()
}

func splitSQL(sql string) []string {
	// Simple split by semicolon, respecting quotes and dollar quotes
	var statements []string
	var current strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	inDollarQuote := false
	dollarTag := ""

	for i := 0; i < len(sql); i++ {
		ch := sql[i]
		current.WriteByte(ch)

		switch {
		case !inDoubleQuote && !inDollarQuote && ch == '\'':
			inSingleQuote = !inSingleQuote
		case !inSingleQuote && !inDollarQuote && ch == '"':
			inDoubleQuote = !inDoubleQuote
		case !inSingleQuote && !inDoubleQuote && ch == '$':
			// Check for dollar quote start/end
			if i+1 < len(sql) && sql[i+1] == '$' {
				inDollarQuote = !inDollarQuote
				current.WriteByte('$')
				i++
			} else if !inDollarQuote && i+1 < len(sql) && isLetter(sql[i+1]) {
				// Start of dollar tag
				j := i + 1
				for j < len(sql) && (isLetter(sql[j]) || isDigit(sql[j]) || sql[j] == '_') {
					j++
				}
				if j < len(sql) && sql[j] == '$' {
					dollarTag = sql[i+1 : j]
					inDollarQuote = true
					current.WriteString(sql[i+1 : j+1])
					i = j
				}
			} else if inDollarQuote && i+1 < len(sql) && sql[i+1] == '$' {
				// End of dollar quote
				inDollarQuote = false
				current.WriteByte('$')
				i++
			}
		case inDollarQuote && ch == '$' && i+1 < len(sql) && sql[i+1] == '$':
			// Could be end tag
			if strings.HasPrefix(sql[i+2:], dollarTag+"$") {
				inDollarQuote = false
				current.WriteString("$$")
				i++
			}
		case !inSingleQuote && !inDoubleQuote && !inDollarQuote && ch == ';':
			statement := current.String()
			upper := strings.ToUpper(statement)
			// SQLite trigger bodies contain internal semicolons. Keep them in one Exec statement.
			if strings.Contains(upper, "CREATE TRIGGER") && strings.Count(upper, "BEGIN") > strings.Count(upper, "END") {
				continue
			}
			statements = append(statements, statement)
			current.Reset()
		}
	}

	if current.Len() > 0 {
		statements = append(statements, current.String())
	}

	return statements
}

func isLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
