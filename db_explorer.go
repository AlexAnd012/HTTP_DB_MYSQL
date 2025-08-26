package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// обращаю ваше внимание - в этом задании запрещены глобальные переменные

type DbExplorer struct {
	db  *sql.DB
	tab map[string][]interface{}
}

func (d *DbExplorer) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case "GET":
		if r.URL.Path == "/" {
			listOfTables := make([]string, 0)
			for k, _ := range d.tab {
				listOfTables = append(listOfTables, k)
				sort.Strings(listOfTables)
			}
			w.Header().Set("Content-Type", "application/json")
			err := json.NewEncoder(w).Encode(map[string]interface{}{
				"response": map[string]interface{}{
					"tables": listOfTables,
				},
			})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		trimUrl := strings.TrimSuffix(r.URL.Path, "/")
		separateUrl := strings.Split(trimUrl, "/")
		if len(separateUrl) == 2 && separateUrl[1] != "" {
			s := strings.Split(separateUrl[1], "?")
			tabName := s[0]

			if _, ok := d.tab[tabName]; !ok {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				err := json.NewEncoder(w).Encode(map[string]string{
					"error": "unknown table",
				})
				if err != nil {
					http.Error(w, err.Error(), http.StatusNotFound)
					return
				}
				return
			}
			lim := 5
			off := 0
			limit := r.URL.Query().Get("limit")
			if limit != "" {
				if v, err := strconv.Atoi(limit); err == nil && v > 0 {
					lim = v
				}
			}

			offset := r.URL.Query().Get("offset")
			if offset != "" {
				if v, err := strconv.Atoi(offset); err == nil && v >= 0 {
					off = v
				}
			}

			query := fmt.Sprintf("SELECT * FROM %s LIMIT ? OFFSET ?", tabName)
			rows, err := d.db.Query(query, lim, off)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			records := make([]map[string]interface{}, 0)
			cols, err := rows.Columns()
			if err != nil {
				fmt.Println(err)
			}
			for rows.Next() {
				values := make([]interface{}, len(cols))
				pointers := make([]interface{}, len(cols))

				for j := range values {
					pointers[j] = &values[j]
				}
				err := rows.Scan(pointers...)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				record := make(map[string]interface{})
				for i, col := range cols {
					val := *(pointers[i].(*interface{}))
					if val == nil {
						record[col] = nil
						continue
					}
					switch v := val.(type) {
					case string:
						record[col] = v
					case float64:
						record[col] = v
					case int64:
						record[col] = v
					case []byte:
						record[col] = string(v)
					default:
						http.Error(w, fmt.Sprintf("unsupported type: %T", val), http.StatusInternalServerError)
						return
					}
				}
				records = append(records, record)
			}
			rows.Close()
			w.Header().Set("Content-Type", "application/json")
			err = json.NewEncoder(w).Encode(map[string]interface{}{
				"response": map[string]interface{}{
					"records": records,
				},
			})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)

				return
			}
		}
		if len(separateUrl) == 3 && separateUrl[1] != "" {
			tabName := separateUrl[1]
			id := separateUrl[2]

			if _, ok := d.tab[tabName]; ok {
				type Column struct {
					Name  sql.NullString
					Key   sql.NullString
					Extra sql.NullString
				}
				query_data := fmt.Sprintf("SHOW FULL COLUMNS FROM %s", tabName)
				rows1, err := d.db.Query(query_data)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				defer rows1.Close()
				columns := make([]Column, 0)

				for rows1.Next() {
					var field, colType, collation, null, key, defaultVal, extra, privileges, comment sql.NullString
					if err := rows1.Scan(&field, &colType, &collation, &null, &key, &defaultVal, &extra, &privileges, &comment); err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}

					columns = append(columns, Column{
						Name:  field,
						Key:   key,
						Extra: extra,
					})
				}

				var pk string
				for _, col := range columns {
					if col.Key.String == "PRI" && col.Extra.String == "auto_increment" {
						pk = col.Name.String
						break
					}
				}

				query := fmt.Sprintf("SELECT * FROM %s WHERE %s = ? ", tabName, pk)
				rows, err := d.db.Query(query, id)

				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)

					return
				}

				cols, err := rows.Columns()
				if err != nil {
					fmt.Println(err)
				}
				record := make(map[string]interface{})

				if rows.Next() {

					values := make([]interface{}, len(cols))
					pointers := make([]interface{}, len(cols))
					for j := range values {
						pointers[j] = &values[j]
					}
					err = rows.Scan(pointers...)

					for i, col := range cols {

						val := *(pointers[i].(*interface{}))
						if val == nil {
							record[col] = nil
							continue
						}
						switch v := val.(type) {
						case string:
							record[col] = v
						case float64:
							record[col] = v
						case int64:
							record[col] = v
						case []byte:
							record[col] = string(v)
						default:
							http.Error(w, fmt.Sprintf("unsupported type: %T", val), http.StatusInternalServerError)
							return
						}
					}
					rows.Close()
					w.Header().Set("Content-Type", "application/json")
					err = json.NewEncoder(w).Encode(map[string]interface{}{
						"response": map[string]interface{}{
							"record": record,
						},
					})
					if err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
				} else {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusNotFound)
					err := json.NewEncoder(w).Encode(map[string]string{
						"error": "record not found",
					})
					if err != nil {
						http.Error(w, err.Error(), http.StatusNotFound)
						return
					}
					return
				}

			}
		}
	case "PUT":
		path := strings.TrimSuffix(r.URL.Path, "/")
		separateUrl := strings.Split(path, "/")
		if len(separateUrl) == 2 && separateUrl[1] != "" {
			tabName := separateUrl[1]
			if _, ok := d.tab[tabName]; ok {
				body := make(map[string]interface{})
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				type Column struct {
					Name  sql.NullString
					Key   sql.NullString
					Extra sql.NullString
					Null  sql.NullString
				}

				queryCols := fmt.Sprintf("SHOW FULL COLUMNS FROM `%s`", tabName)
				rows, err := d.db.Query(queryCols)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				defer rows.Close()

				colsMeta := make([]Column, 0)
				for rows.Next() {
					var field, colType, collation, null, key, defaultVal, extra, privileges, comment sql.NullString
					if err := rows.Scan(&field, &colType, &collation, &null, &key, &defaultVal, &extra, &privileges, &comment); err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					colsMeta = append(colsMeta, Column{Name: field, Key: key, Extra: extra, Null: null})
				}

				var pk string
				pkAutoInc := false
				validColumns := make(map[string]bool)

				for _, c := range colsMeta {
					validColumns[c.Name.String] = true
					if c.Key.String == "PRI" {
						pk = c.Name.String
						if strings.Contains(c.Extra.String, "auto_increment") {
							pkAutoInc = true
						}
					}
				}

				filteredBody := make(map[string]interface{})
				for k, v := range body {
					if validColumns[k] {
						filteredBody[k] = v
					}
				}

				required := make(map[string]bool)
				for _, c := range colsMeta {
					if c.Null.String == "NO" {
						if c.Name.String == pk && pkAutoInc {
							continue
						}
						required[c.Name.String] = true
					}
				}

				pkVal, hasPk := body[pk]

				missing := make([]string, 0)
				for col := range required {
					if _, ok := filteredBody[col]; !ok {
						missing = append(missing, col)
					}
				}

				ignorePK := pkAutoInc && hasPk && len(missing) == 0

				if ignorePK {
					delete(filteredBody, pk)
				} else {
					if hasPk {
						filteredBody[pk] = pkVal
					}
					for _, col := range missing {
						if col == pk {
							continue
						}
						filteredBody[col] = ""
					}
				}

				if len(filteredBody) == 0 {
					http.Error(w, "empty body", http.StatusBadRequest)
					return
				}

				columnsList := make([]string, 0, len(filteredBody))
				placeholders := make([]string, 0, len(filteredBody))
				values := make([]interface{}, 0, len(filteredBody))

				orderedKeys := make([]string, 0, len(filteredBody))
				for k := range filteredBody {
					orderedKeys = append(orderedKeys, k)
				}
				sort.Strings(orderedKeys)

				for _, k := range orderedKeys {
					columnsList = append(columnsList, fmt.Sprintf("`%s`", k))
					placeholders = append(placeholders, "?")
					values = append(values, filteredBody[k])
				}

				query := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES (%s)",
					tabName, strings.Join(columnsList, ","), strings.Join(placeholders, ","))

				result, err := d.db.Exec(query, values...)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				var outId interface{}
				switch {
				case ignorePK:
					id, err := result.LastInsertId()
					if err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					outId = id
				case pkAutoInc && !hasPk:
					id, err := result.LastInsertId()
					if err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					outId = id
				default:
					outId = filteredBody[pk]
				}

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"response": map[string]interface{}{
						pk: outId,
					},
				})
			}
		}

	case "POST":
		path := strings.TrimSuffix(r.URL.Path, "/")
		separateUrl := strings.Split(path, "/")
		if len(separateUrl) == 3 && separateUrl[1] != "" {
			tabName := separateUrl[1]
			id := separateUrl[2]
			if _, ok := d.tab[tabName]; ok {

				body := make(map[string]interface{})
				err := json.NewDecoder(r.Body).Decode(&body)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				type Column struct {
					Name    sql.NullString
					Key     sql.NullString
					Extra   sql.NullString
					Null    sql.NullString
					ColType sql.NullString
				}
				query_data := fmt.Sprintf("SHOW FULL COLUMNS FROM %s", tabName)
				rows, err := d.db.Query(query_data)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				defer rows.Close()

				columns := make([]Column, 0)
				for rows.Next() {
					var field, colType, collation, null, key, defaultVal, extra, privileges, comment sql.NullString
					if err := rows.Scan(&field, &colType, &collation, &null, &key, &defaultVal, &extra, &privileges, &comment); err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					columns = append(columns, Column{
						Name:    field,
						ColType: colType,
						Key:     key,
						Extra:   extra,
						Null:    null,
					})
				}

				var pk string
				for _, col := range columns {
					if col.Key.String == "PRI" && col.Extra.String == "auto_increment" {
						pk = col.Name.String
						break
					}
				}

				if _, hasID := body[pk]; hasID {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					json.NewEncoder(w).Encode(map[string]string{
						"error": fmt.Sprintf("field %s have invalid type", pk),
					})
					return
				}

				for key, val := range body {
					var colInfo *Column
					for _, c := range columns {
						if c.Name.String == key {
							colInfo = &c
							break
						}
					}

					switch val.(type) {
					case string:
					case nil:
						if colInfo == nil || colInfo.Null.String != "YES" {
							w.Header().Set("Content-Type", "application/json")
							w.WriteHeader(http.StatusBadRequest)
							json.NewEncoder(w).Encode(map[string]string{
								"error": fmt.Sprintf("field %s have invalid type", key),
							})
							return
						}
					default:
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusBadRequest)
						json.NewEncoder(w).Encode(map[string]string{
							"error": fmt.Sprintf("field %s have invalid type", key),
						})
						return
					}
				}

				query := fmt.Sprintf("UPDATE %s SET ", tabName)
				columnName := make([]string, 0)
				columnValues := make([]interface{}, 0)
				for key, value := range body {
					columnName = append(columnName, key)
					columnValues = append(columnValues, value)
				}
				for i := 0; i < len(columnName); i++ {
					if i != len(columnName)-1 {
						query += fmt.Sprintf("`%s` = ?,", columnName[i])
					} else {
						query += fmt.Sprintf("`%s` = ?", columnName[i])
					}
				}
				query1 := fmt.Sprintf(" WHERE %s = ?", pk)
				query = query + query1
				columnValues = append(columnValues, id)

				result, err := d.db.Exec(query, columnValues...)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				affected, _ := result.RowsAffected()

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"response": map[string]interface{}{
						"updated": affected,
					},
				})
			}
		}

	case "DELETE":
		path := strings.TrimSuffix(r.URL.Path, "/")
		separateUrl := strings.Split(path, "/")
		if len(separateUrl) == 3 && separateUrl[1] != "" {
			tabName := separateUrl[1]
			id := separateUrl[2]
			if _, ok := d.tab[tabName]; ok {
				query := fmt.Sprintf("DELETE FROM %s WHERE id = ? ", tabName)

				result, err := d.db.Exec(query, id)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				insertId, err := result.LastInsertId()
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				affected, _ := result.RowsAffected()
				if affected == 0 {
					w.Header().Set("Content-Type", "application/json")
					err = json.NewEncoder(w).Encode(map[string]interface{}{
						"response": map[string]int{
							"deleted": 0,
						},
					})
					if err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
					}
					return
				}
				insertId--
				w.Header().Set("Content-Type", "application/json")
				err = json.NewEncoder(w).Encode(map[string]interface{}{
					"response": map[string]interface{}{
						"deleted": 1,
					},
				})
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
			}

		}
	default:
	}
}

func NewDbExplorer(db *sql.DB) (http.Handler, error) {
	tables := make(map[string][]interface{})
	table, err := db.Query("SHOW TABLES")
	if err != nil {
		fmt.Println(err)
	}

	row := []interface{}{}
	var tableName string
	tablesName := make([]string, 0)

	for table.Next() {
		defer table.Close()
		table.Scan(&tableName)
		tablesName = append(tablesName, tableName)
	}
	for _, name := range tablesName {

		query := fmt.Sprintf("SHOW FULL COLUMNS FROM `%s`", name)
		rows, err := db.Query(query)
		if err != nil {
			fmt.Println(err)
		}
		cols, err := rows.Columns()
		if err != nil {
			fmt.Println(err)
		}
		for rows.Next() {
			defer rows.Close()

			values := make([]interface{}, len(cols))
			for i := range values {
				values[i] = new(interface{})
			}
			err = rows.Scan(values...)
			if err != nil {
				fmt.Println(err)
			}
			row = append(row, values)

		}
		tables[name] = row

	}

	myStruct := DbExplorer{
		db:  db,
		tab: tables,
	}

	return &myStruct, nil
}
