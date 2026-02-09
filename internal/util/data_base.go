package util

// Requires database with sequence/auto-increment support
// func generateCode(db *sql.DB) (string, error) {
//     var id int64

//     // PostgreSQL example
//     err := db.QueryRow(`
//         INSERT INTO code_sequence DEFAULT VALUES
//         RETURNING id
//     `).Scan(&id)

//     if err != nil {
//         return "", err
//     }

//     code := id % 1_000_000
//     return fmt.Sprintf("%06d", code), nil
// }
