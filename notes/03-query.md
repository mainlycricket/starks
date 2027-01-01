## PostgreSQL Query

- This phase is concerned with the execution of basic DDL & DML commands, e.g., CREATE, SELECT, UPDATE, DELETE, etc.
- And, as in the [Authentication Docs](./02-authentication.md), we will understand each message with byte-level information at the TCP level.

### Index

1. [Query Overview](#query-overview)
2. [Simple Query Overview](#simple-query-overview)
3. [Extended Query Overview](#extended-query-overview)
4. [Simple Query at TCP level](#simple-query-at-tcp-level)
5. [Extended Query at TCP level](#extended-query-at-tcp-level)
6. [Prepared Statements](#prepared-statements)

### Query Overview

- To satisfy the `database/sql` API for querying, the driver needs to implement the following interfaces:

  ```go
    type Conn interface {
      Prepare(query string) (driver.Stmt, error)
      Close() error
      Begin() (Tx, error)
    }

    type ConnPrepareContext interface {
      PrepareContext(ctx context.Context, query string) (driver.Stmt, error)
    }

    type Stmt interface {
      Query(args []driver.Value) (driver.Rows, error)
      Exec(args []driver.Value) (driver.Result, error)
      NumInput() int
      Close() error
    }

    type StmtQueryContext interface {
      QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error)
    }

    type StmtExecContext interface {
      ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error)
    }

    type Queryer interface {
      Query(query string, args []driver.Value) (driver.Rows, error)
    }

    type QueryerContext interface {
      QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error)
    }

    type Execer interface {
      Exec(query string, args []driver.Value) (driver.Result, error)
    }

    type ExecerContext interface {
      ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error)
    }

    type Rows interface {
      Columns() []string
      Next(dest []driver.Value) error
      Close() error
    }

    type RowsNextResultSet interface {
      Rows
      HasNextResultSet() bool
      NextResultSet() error
    }

    type Result interface {
      LastInsertId() (int64, error)
      RowsAffected() (int64, error)
    }
  ```

- The `driver.Conn` interface requires the implementation of `Prepare()`, `Close()` and `Begin()`. Additionally, the driver needs to implement the `driver.Stmt`, `driver.Rows` and `driver.Result` interfaces to support statement execution and result handling. The other interfaces listed above are optional, but Starks implements them as well.

> [!NOTE]
> We will not discuss `conn.Close()` and `conn.Begin()` methods in this chapter.

- The modern `database/sql` API prefers the context-aware methods to support query cancellation. In _Starks_, we implement context-aware methods only, and in non-context methods, we invoke the corresponding context-aware method with `context.Background()` as the argument.

- The `database/sql` API also supports the following two functions:

  ```go
    QueryRow(q string, args ...any) *sql.Row
    QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
  ```

- But the driver doesn't need to implement these functions, as `database/sql` handles this internally by using the driver's implementation of `Query()` & `QueryContext()` functions & the `Rows` interface.

- From the protocol point of view, all the querying is performed with two approaches:
  1. Simple Query (no extra arguments can be passed with the query string)
  2. Extended Query (arguments can be passed along with the query string)

- When `Query()` or `QueryContext()` is called, the simple query approach is used if there are no arguments; otherwise, the extended query approach is used.

- For `Exec()` and `ExecContext()`, the extended query approach is always used in `Starks`. If the SQL query passed in these functions returns any data rows, the frontend discards the data row messages, as the result interface allows access to the `RowsAffected` count only. The `LastInsertId()` function always returns an error, as PostgreSQL doesn't support a generic last-insert-ID mechanism.

### Simple Query Overview

- Used for simple queries when we don't need to pass external argument values.
- If we need to pass any argument values, they should be appended to the SQL query string itself. However, it is usually avoided due to security concerns, especially if the argument values are received from an external source, e.g., user input.
- Can be used to execute multiple queries together in an implicit transaction unless explicit transaction-control commands change that behaviour. Multiple result sets can be returned in this case.
- Generally used for simple SELECT commands, although there is no such restriction.
- Some SQL examples:

  ```sql
  -- Simple Select Query
  SELECT COUNT(id) FROM users WHERE is_active = TRUE;

  -- Simple Insert Query
  INSERT INTO users (email) VALUES ('admin@example.com');

  -- Multiple read SQL queries in a single command
  SELECT is_active FROM users WHERE id = 1; SELECT balance FROM accounts WHERE user_id = 1;
  ```

- Go `database/sql` API usage example for a single result set:

  ```go
  query := "SELECT names FROM users WHERE id < 5;"

  res, err := conn.QueryContext(context.Background(), query)
  if err != nil {
    log.Fatalf("error in QueryContext: %v", err)
  }

  defer res.Close()

  for res.Next() {
    var name string

    if err := res.Scan(&name); err != nil {
      log.Fatalf("error in res.Scan: %v", err)
    }

    log.Println("name value", name)
  }

  if err := res.Err(); err != nil {
    log.Fatalf("error in res.Err: %v", err)
  }
  ```

> [!NOTE]
> In the `database/sql` API, the `Next() bool` function tells whether any rows remain and the `Scan(...any) error` function is used to access the column values. But the driver needs to implement the `Next(dest []driver.Value) error` function only.
>
> To indicate the end of rows in the current result set, an `io.EOF` error is returned, so the `Next()` function in the `database/sql` API returns a `false` value to break the loop. Otherwise, the column values are scanned to the passed addresses, and a scanning error is returned if there is one.
>
> Also, the `Close() error` function is implemented to discard any unconsumed messages which are a part of the response bytes from the server.

- Go `database/sql` API usage example for multiple result sets:

  ```go
  query := `SELECT name FROM users WHERE is_active = TRUE;
    SELECT name FROM users WHERE is_active = FALSE;`

  res, err := conn.QueryContext(context.Background(), query)
  if err != nil {
      log.Fatalf("error in QueryContext: %v", err)
  }

  defer res.Close()

  var allUsers [][]string

  for {
      var users []string

      for res.Next() {
          var name string

          if err := res.Scan(&name); err != nil {
              log.Fatalf("error in res.Scan: %v", err)
          }

          users = append(users, name)
      }

      allUsers = append(allUsers, users)

      if !res.NextResultSet() {
          break
      }
  }

  if err := res.Err(); err != nil {
      log.Fatalf("error in res.Err: %v", err)
  }
  ```

> [!NOTE]
> In the `database/sql` API, the `NextResultSet() bool` function tells whether there are remaining result sets. However, the driver needs to implement `HasNextResultSet() bool` and `NextResultSet() error` methods.
>
> The `database/sql` API internally uses these `HasNextResultSet()` & `NextResultSet()` methods in the `NextResultSet() bool` and `Next() bool` methods.

### Extended Query Overview

- Used for queries when we need to pass external argument values.
- The argument values are denoted with `$n`, where 'n' is the argument number.
- Can be used to execute only one query at a time.

- Go `database/sql` API usage example for a simple read:

  ```go
  query := "SELECT names FROM users WHERE is_active = $1;"

  res, err := conn.QueryContext(context.Background(), query, true)
  if err != nil {
    log.Fatalf("error in QueryContext: %v", err)
  }

  defer res.Close()

  for res.Next() {
    var name string

    if err := res.Scan(&name); err != nil {
      log.Fatalf("error in res.Scan: %v", err)
    }
  }

  if err := res.Err(); err != nil {
    log.Fatalf("error in res.Err: %v", err)
  }
  ```

- Go `database/sql` API usage example for insertion:

  ```go
  query := "INSERT INTO users (name, is_active) VALUES($1, $2);"

  res, err := conn.ExecContext(context.Background(), query, "mainlycricket", true)
  if err != nil {
    log.Fatalf("error in ExecContext: %v", err)
  }

  rowsAffected, err := res.RowsAffected()
  if err != nil {
  	log.Fatalf("error in RowsAffected: %v", err)
  }

  log.Println("rows inserted", rowsAffected)
  ```

### Simple Query at TCP level

- We must recall a couple of things:
  - only the query string is sent for execution,
  - there could be multiple result sets as the string can contain multiple queries.
- So, first the frontend/client sends the `SimpleQuery` message containing the SQL query.
- For each SQL command, the backend sends a `CommandComplete` message. If the command produces result columns, the backend first sends a `RowDescription` message, followed by zero or more `DataRow` messages.
- Finally, the backend sends a `ReadyForQuery` message to signal the end of query processing, and now it is ready to execute the next query.

> [!NOTE]
> If the SQL query is an empty string, the backend returns an [`EmptyQueryResponse` message](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-EMPTYQUERYRESPONSE) instead of a `CommandComplete` message.

![Simple Query Flowchart](./assets/simple_query_flowchart.png "Simple Query Flowchart")

#### Step 1 - Frontend sends query to Backend:

- The frontend sends the SQL query string to initiate the execution.

  ##### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-QUERY).
  - Byte1: Single byte with value 'Q', indicating a query message
  - Int32: Length of the message in bytes, including self
  - String: The null-terminated SQL query

  ##### Example

  ```go
  queryMessage := []byte{
    // bytes representation of 'Q', indicating query message
    81,

    // length of the message, including self
    0, 0, 0, 48,

    // so, the next 44 bytes contain the SQL query and its terminating null byte
    // SELECT id, name FROM houses WHERE id = 169

    // `SELECT `
    83, 69, 76, 69, 67, 84, 32,

    // `id, name `
    105, 100, 44, 32, 110, 97, 109, 101, 32,

    // `FROM houses `
    70, 82, 79, 77, 32, 104, 111, 117, 115, 101, 115, 32,

    // `WHERE `
    87, 72, 69, 82, 69, 32,

    // `id = 169`
    105, 100, 32, 61, 32, 49, 54, 57,

    // `;`
    59,

    // termination byte
    0,
  }
  ```

#### Step 2 - Backend sends Row Description message to Frontend:

- The backend, for each result set returned, sends a `RowDescription` message containing the column names and other info.

  ##### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-ROWDESCRIPTION).
  - Byte1: Single byte with value 'T', indicating a row description message
  - Int32: Length of the message in bytes, including self
  - Int16: Number of fields/columns in each row (can be 0)
  - Then, for each field:
    - String: field name, terminated by a null byte
    - Int32: Object ID of the table to which the column belongs; otherwise it's 0
    - Int32: attribute number of column if it belongs to a table, otherwise 0
    - Int32: Object ID of the field's data type
    - Int16: data type size, negative values for variable-width types
    - Int32: the type modifier of the data type
    - Int16: 0 if the value is in text format, 1 if it is in binary format

  #### Example

  ```go
  rowDescriptionMessage := []byte{
    // bytes representation of 'T', indicating Row Description message
    84,

    // length of the message, including self
    0, 0, 0, 50,

    // number of columns, so info of two columns will follow
    0, 2,

    // the first column (id - integer)

    // null-byte terminated column name (`id`)
    105, 100, 0,

    // Object ID of the table (16397) to which this column belongs,
    // SELECT '<table_name>'::regclass::oid;
    0, 0, 64, 13,

    // attribute number of the column (first),
    // SELECT attnum FROM pg_attribute WHERE attrelid = 16397 AND attname = 'id';
    0, 1,

    // Object ID of the field's data type (integer - 23)
    // SELECT oid FROM pg_type WHERE typname = 'int4';
    0, 0, 0, 23,

    // data type size (4 bytes)
    // SELECT typlen FROM pg_type WHERE oid = 23;
    0, 4,

    // type modifier of the data type (-1)
    // SELECT atttypmod FROM pg_attribute where attrelid = 16397 AND attname = 'id';
    255, 255, 255, 255,

    // format code - 0 meaning text
    0, 0,

    // null-byte terminated column name (`name`)
    110, 97, 109, 101, 0,

    // Object ID of the table (16397) to which this column belongs,
    // SELECT '<table_name>'::regclass::oid;
    0, 0, 64, 13,

    // attribute number of the column (second),
    // SELECT attnum FROM pg_attribute WHERE attrelid = 16397 AND attname = 'name';
    0, 2,

    // Object ID of field data type (varchar - 1043)
    // SELECT oid FROM pg_type WHERE typname = 'varchar';
    0, 0, 4, 19,

    // data type type size (because variable length)
    // SELECT typlen FROM pg_type WHERE oid = 1043;
    255, 255,

    // type modifier of the data type (204)
    // SELECT atttypmod FROM pg_attribute where attrelid = 16397 AND attname = 'name';
    0, 0, 0, 204,

    // format code - 0 meaning text
    0, 0,
  }
  ```

> [!NOTE]
> PostgreSQL manages Object IDs of tables and data types, etc., to store metadata about them.

#### Step 3 - Backend sends Data Row messages to Frontend:

- For each data row of the current result set, the backend sends a `DataRow` message.

  ##### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-DATAROW).
  - Byte1: Single byte with value 'D', indicating a data row message
  - Int32: Length of the message in bytes, including self
  - Int16: Number of fields/columns in each row (can be 0)
  - Then, for each field:
    - Int32: length of the column value, -1 if it is NULL
    - Byten: value of the column

  #### Example

  ```go
  dataRowMessage := []byte{
    // bytes representation of 'D', indicating Data Row message
    68,

    // length of the message, including self
    0, 0, 0, 22,

    // number of columns, so two column values will follow
    0, 2,

    // the first column (id - 169)

    // length of the value - 3 bytes,
    0, 0, 0, 3,

    // byte representation of the value `169` in the text format
    49, 54, 57,

    // the second column (name - Stark)

    // length of the value - 5 bytes,
    0, 0, 0, 5,

    // byte representation of the value `Stark` in the text format
    83, 116, 97, 114, 107,
  }
  ```

> [!NOTE]
> If the query does not produce result columns, the backend doesn't send `RowDescription` and `DataRow` messages.

#### Step 4 - Backend sends Command Complete message to Frontend:

- The backend sends a `CommandComplete` message containing info about the SQL command executed.
- On receiving this message, the `rows.Next(dest []driver.Value) error` function should return an `io.EOF` error, so the `rows.Next() bool` function in the `database/sql` API understands that there are no more data rows.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-COMMANDCOMPLETE).
  - Byte1: Single byte with value 'C', indicating a Command Complete message
  - Int32: Length of the message in bytes, including self
  - String: Command Tag, terminated by a null byte.
    - For the INSERT Command, it is `INSERT <oid> <rows_inserted>`. The value of `oid` is always 0.
    - For other DML commands such as `SELECT`, `DELETE`, `UPDATE`, etc., it is `<COMMAND_TAG> <rows_count>`.
    - For DDL commands such as `CREATE TABLE`, `DROP TABLE`, etc., it just returns the command tag.

  #### Example

  ```go
  commandCompleteMessage := []byte{
    // byte representation of 'C', indicating Command Complete message
    67,

    // length of the message, including self
    0, 0, 0, 13,

    // so the next 9 bytes contain the command tag string

    // `SELECT 1`
    83, 69, 76, 69, 67, 84, 32, 49,

    // the null termination byte
    0,
  }
  ```

#### Step 5 - Backend sends ReadyForQuery message to Frontend:

- Finally, the backend sends a `ReadyForQuery` message to indicate the end of result sets.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-READYFORQUERY).
  - Byte1: Single byte with value 'Z', indicating a `ReadyForQuery` message
  - Int32: Length of the message in bytes, including self.
  - Byte1:
    - Indicates the current status of the database transaction
    - `I` if the backend is not in a transaction block
    - `T` if the backend is in a transaction block
    - `E` if the backend is in a failed transaction block

  #### Example

  ```go
  readyForQueryMessage := []byte{
    // byte representation of 'Z', indicating ReadyForQuery message
    90,

    // length of the message, including self
    0, 0, 0, 5,

    // byte representation of 'I', indicating the backend is not in a transaction block
    73,
  }
  ```

### Extended Query at TCP level

- We must recall a couple of things:
  - only one SQL query can be executed at a time with the extended query approach,
  - zero or more argument values can be supplied
  - The `Query()` and `QueryContext()` functions use the extended query approach when the number of arguments is at least 1, and the `Exec()` & `ExecContext()` functions always use the extended query approach.
- So, first the frontend/client sends the following messages:
  - a `Parse` message containing the SQL query, along with parameter data type information,
  - a `Bind` message containing the actual parameter values,
  - a `Describe` message, requesting the backend to send back the `RowDescription` message and optionally a `ParameterDescription` message,
  - an `Execute` message to actually execute the SQL query,
  - finally a `Sync` message to synchronise the frontend and backend state.
- Then, the frontend consumes the following messages received from the backend:
  - a `ParseComplete` message if the SQL statement was parsed successfully; otherwise an error message.
  - a `BindComplete` message if the parameter values were bound successfully, otherwise an error message.
  - a `ParameterDescription` message containing the parameters' Object IDs if the `Describe` message instructed the backend to describe the Prepared Statement.
  - if the SQL query was supposed to return any rows, a `RowDescription` message and zero or more `DataRow` messages; otherwise, a `NoData` message. It is important to clarify that if the SQL query included a `SELECT` command or the `RETURNING` clause or any other such command or clause, it is "supposed" to return data rows, even though it might not actually return any data rows, and in that case, the backend sends only the `RowDescription` message.
  - a `CommandComplete` message.
  - finally, a `ReadyForQuery` message to signal the end of query execution.

![Extended Query Flowchart](./assets/extended_query_flowchart.png "Extended Query Flowchart")

#### Step 1: Frontend sends Parse message to Backend

- The `Parse` message includes the SQL query to be executed
- Optionally, info about parameters can also be passed.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-PARSE).
  - Byte1: Single byte with value 'P', indicating a `Parse` message
  - Int32: Length of the message in bytes, including self.
  - String: Name of the destination prepared statement (can be empty) terminated by a null byte.
  - String: The SQL query terminated by a null byte
  - Int16:
    - The number of parameters whose datatype the frontend wants to specify,
    - It doesn't necessarily denote the actual number of parameters to be passed,
    - It can be 0 if the frontend wants the backend to infer datatypes of all the parameters automatically.
    - If it is non-zero, representing the number of parameters, then, for each parameter (if the frontend wants to specify the datatype):
      - Int32:
        - Object ID of the parameter datatype,
        - `SELECT oid FROM pg_type WHERE typname = '<datatype_name>';`
        - it can be 0 if the frontend wants to leave it unspecified,

  #### Example

  ```go
  parseMessage := []byte{
    // bytes representation of 'P', indicating Parse message
    80,

    // length of the message, including self
    0, 0, 0, 46,

    // null-terminated destination prepared statement name
    // we are sending an empty destination prepared statement name
    0,

    // `INSERT INTO houses (name) VALUES ($1);`

    // bytes representation of `INSERT `
    73, 78, 83, 69, 82, 84, 32,

    // bytes representation of `INTO `
    73, 78, 84, 79, 32,

    // byte representation of `houses (name) `
    104, 111, 117, 115, 101, 115, 32, 40, 110, 97, 109, 101, 41, 32,

    // bytes representation of `VALUES ($1)`
    86, 65, 76, 85, 69, 83, 32, 40, 36, 49, 41,

    // bytes representation of `;`
    59,

    // the null termination byte
    0,

    // number of parameters whose datatype is specified
    0, 0,

    // no more bytes since the frontend doesn't want to specify the datatype of any parameter
  }
  ```

#### Step 2: Frontend sends Bind message to Backend

- The `Bind` includes the actual parameter values to be bound with the SQL query sent in the `Parse` message.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-BIND).
  - Byte1: Single byte with value 'B', indicating a `Bind` message
  - Int32: Length of the message in bytes, including self.
  - String: Name of the destination portal (can be empty) terminated by a null byte
  - String: Name of the source prepared statement (sent in the Parse message) terminated by a null byte
  - Int16:
    - number of parameter format codes that follow
    - Its value is 0 if there are no parameter values, or if all the values are in text format
    - If its value is 1, the specified format code is applied to all parameter values
    - Otherwise, it can also be equal to `C`, the number of parameter values; then a format code is specified individually for each parameter
  - Int16[C]:
    - format code values for parameter values as per the previous Int16 bytes values
    - if the previous value was 0, no values are required for this part,
    - if the previous value was 1, the specified format code is used for all the parameters
    - otherwise, format codes are specified for all the `C` parameters individually
    - 0 denotes text format value, 1 denotes binary format value
  - Int16:
    - Denotes 'i': Number of actual parameter values (can be 0).
    - Then, for 'i' parameter values:
      - Int32: length of the parameter value ('n')
      - Byten: the parameter value, which is 'n' bytes long
    - If the parameter value is `NULL`, the length should be set as -1 and no bytes are needed for value
    - If the length is set to 0, it means an empty value, not `NULL`
  - Int16:
    - number of result-column format codes that follow
    - Its value is 0 if there are no result columns, or if all the columns are in text format
    - If its value is 1, the specified format code is applied to all result columns
    - Otherwise, it can also be equal to `R`, the number of result columns; then the format code is specified individually for each column
  - Int16[R]:
    - format code values for result column values as per the previous Int16 bytes values
    - if the previous value was 0, no values are required for this part
    - if the previous value was 1, the specified format code is used for all the result columns
    - otherwise, format codes are specified for all the `R` columns individually
    - 0 denotes a text format value, 1 denotes a binary format value

  #### Example

  ```go
  bindMessage := []byte{
    // bytes representation of 'B', indicating Bind message
    66,

    // length of the message, including self
    0, 0, 0, 21,

    // name of destination portal (empty) terminated by a null byte
    0,

    // name of source prepared statement (empty) sent in the previous step, terminated by a null byte
    0,

    // parameter format code info, 0 indicating text format values
    0, 0,

    // so, no Int16[C] values

    // number of parameter values that follow - 1.
    0, 1,

    // the first and only parameter to specify the value of 'name' column

    // length of the parameter value
    0, 0, 0, 5,

    // bytes representation of the actual parameter value `Stark`
    83, 116, 97, 114, 107,

    // result-column format codes, 0 indicating default text format
    0, 0,

    // so, no Int16[R] values
  }
  ```

> [!NOTE]
> In the `Parse` message, the prepared statement name is specified, so, in the `Bind` message, the frontend can specify to which prepared statement these parameter values should be bound.
>
> Also, if the same query is required to be executed multiple times, the backend won't need to parse it every time. We can then send the query with a name once and get it parsed. Then, to bind the query with different parameter values, we can use the prepared statement name to identify the query string.

#### Step 3: Frontend sends Describe message to Backend

- The `Describe` message instructs the backend to describe a prepared statement or a destination portal.
- If the frontend requests to describe the prepared statement, the backend sends a `ParameterDescription` message, which allows the frontend to verify the parameter data types inferred by the backend.
- Then, in both cases — whether it is a Prepared Statement or Destination Portal — the backend sends a `RowDescription` message (if the query is supposed to return any rows) or a `NoData` message (if the query is not supposed to return any rows).

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-DESCRIBE).
  - Byte1: Single byte with value 'D', indicating a `Describe` message
  - Int32: Length of the message in bytes, including self.
  - Byte1: 'S' to describe a prepared statement or 'P' to describe a destination portal
  - String: Name of the prepared statement or the destination portal, depending on the target specified in the previous byte, terminated by a null byte.

  #### Example

  ```go
  describeMessage := []byte{
    // bytes representation of 'D', indicating Describe message
    68,

    // length of the message, including self
    0, 0, 0, 6,

    // so the next 2 bytes contain the actual message

    // bytes representation of 'S' - to describe the prepared statement
    83,

    // name of the prepared statement (empty), terminated by a null byte
    0,
  }
  ```

#### Step 4: Frontend sends Execute message to Backend

- The `Execute` message tells the backend to execute the SQL query sent in the `Parse` message, bound with the parameter values sent in the `Bind` message.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-EXECUTE).
  - Byte1: Single byte with value 'E', indicating an Execute message
  - Int32: Length of the message in bytes, including self.
  - String: Name of the destination portal terminated by a null byte (sent in the Bind message)
  - Int32:
    - Maximum number of rows to be returned, if the SQL query is supposed to return any rows
    - Its value should be 0 if there is no limit on the number of rows.

  #### Example

  ```go
  executeMessage := []byte{
    // bytes representation of 'E', indicating Execute message
    69,

    // length of the message, including self
    0, 0, 0, 9,

    // so the next 5 bytes contain the actual message

    // name of destination portal (empty) terminated by a null byte
    0,

    // the maximum number of rows to be returned - 0 i.e. no limit
    0, 0, 0, 0,
  }
  ```

> [!NOTE]
> In the `Bind` message, the destination portal name is specified, so, in the `Execute` message, the frontend can specify which destination portal should be executed.

#### Step 5: Frontend sends Sync message to Backend

- The `Sync` message establishes the synchronisation point in the extended query protocol; then, the frontend starts consuming messages from the backend, e.g. `ParseComplete`, `BindComplete` and so on.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-SYNC).
  - Byte1: Single byte with value 'S', indicating a `Sync` message
  - Int32: Length of the message in bytes, including self.

  #### Example

  ```go
  syncMessage := []byte{
    // byte representation of 'S', indicating a Sync message
    83,

    // length of the message, including self
    0, 0, 0, 4,

    // so, no more bytes
  }
  ```

> [!NOTE]
> When PostgreSQL encounters an error while processing an extended-query message, it sends the [`ErrorResponse` message](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-ERRORRESPONSE) and discards subsequent frontend messages until it receives the `Sync` message. It then sends a `ReadyForQuery` message.

#### Step 6: Backend sends Parse Complete message to Frontend

- The `ParseComplete` message indicates that the SQL statement was parsed successfully.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-PARSECOMPLETE).
  - Byte1: Single byte with value '1', indicating a `ParseComplete` message
  - Int32: Length of the message in bytes, including self.

  #### Example

  ```go
  parseCompleteMessage := []byte{
    // byte representation of '1', indicating a Parse Complete message
    49,

    // length of the message, including self
    0, 0, 0, 4,

    // so, no more bytes
  }
  ```

#### Step 7: Backend sends Bind Complete message to Frontend

- The `BindComplete` message indicates that the parameter values were successfully bound to the placeholders (prefixed with '$') in the query string.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-BINDCOMPLETE).
  - Byte1: Single byte with value '2', indicating a `BindComplete` message
  - Int32: Length of the message in bytes, including self.

  #### Example

  ```go
  bindCompleteMessage := []byte{
    // byte representation of '2', indicating a Bind Complete message
    50,

    // length of the message, including self
    0, 0, 0, 4,

    // so, no more bytes
  }
  ```

#### Step 8: Backend sends Parameter Description message to Frontend

- The` ParameterDescription` message tells the frontend about the number and data types of the parameters as inferred by the backend.
- This message is received only if the `Describe` message, sent by the frontend, instructed the backend to describe the Prepared Statement.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-PARAMETERDESCRIPTION).
  - Byte1: Single byte with value 't', indicating a `ParameterDescription` message
  - Int32: Length of the message in bytes, including self.
  - Int16:
    - number of parameters in the statement
    - Its value can be 0 if no parameters are expected for query execution
    - Then, for each parameter:
      - Int32: Object ID of the parameter

  #### Example

  ```go
  parameterDescriptionMessage := []byte{
    // bytes representation of 't', indicating Parameter Description message
    116,

    // length of the message, including self
    0, 0, 0, 10,

    // so, the next 6 bytes contain the actual message

    // number of parameters
    0, 1,

    // Object ID of the first parameter (`name`) - 1043 (varchar)
    // SELECT typname FROM pg_type WHERE oid = 1043;
    0, 0, 4, 19,
  }
  ```

#### Step 9: Backend sends NoData message to Frontend

- The `NoData` message indicates that the SQL query was not supposed to return any rows.
- Again, it is important to clarify that if the SQL query included a `SELECT` command or the `RETURNING` clause or any other such command or clause, it is "supposed" to return data rows, even though it might not actually return any data rows, and in that case, the backend does NOT send the `NoData` message, but a `RowDescription` message and zero or more `DataRow`messages.

  #### Message Format
  - Format Docs [here](http://postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-NODATA).
  - Byte1: Single byte with value 'n', indicating a `NoData` message
  - Int32: Length of the message in bytes, including self.

  #### Example

  ```go
  noDataMessage := []byte{
    // byte representation of 'n', indicating a NoData message
    110,

    // length of the message, including self
    0, 0, 0, 4,

    // so, no more bytes
  }
  ```

> [!NOTE]
> If the SQL query was supposed to return any rows using the SELECT command or a RETURNING clause, the backend would have sent a `RowDescription` message and zero or more `DataRow` messages. The message format of the `RowDescription` message is already explained in [the Simple Query section](#simple-query-at-tcp-level).

#### Step 10: Backend sends Command Complete message to Frontend

- The Command Complete provides info about the SQL command executed.
- This data is used by the `RowsAffected()` function of the `Result` interface in the `Exec` and `ExecContext` functions.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-COMMANDCOMPLETE).
  - Byte1: Single byte with value 'C', indicating a Command Complete message
  - Int32: Length of the message in bytes, including self
  - String: Command Tag, terminated by a null byte.
    - For the INSERT Command, it is `INSERT <oid> <rows_inserted>`. The value of `oid` is always 0.
    - For other DML commands such as `SELECT`, `DELETE`, `UPDATE`, etc., it is `<COMMAND_TAG> <rows_count>`.
    - For DDL commands such as `CREATE TABLE`, `DROP TABLE`, etc., it just returns the command tag.

  #### Example

  ```go
  commandCompleteMessage := []byte{
    // byte representation of 'C', indicating Command Complete message
    67,

    // length of the message, including self
    0, 0, 0, 15,

    // so, the next 11 bytes contain the actual message

    // bytes representation of the command tag - `INSERT 0 1`
    73, 78, 83, 69, 82, 84, 32, 48, 32, 49,

    // the null termination byte
    0,
  }
  ```

> [!NOTE]
> If the SQL query is an empty string, the backend returns an [`EmptyQueryResponse` message](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-EMPTYQUERYRESPONSE) instead of a `CommandComplete` message.

#### Step 11: Backend sends ReadyForQuery message to Frontend

- Finally, the backend sends a `ReadyForQuery` message to indicate the end of the exchange of messages for the current query execution, and the frontend can send the next queries.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-READYFORQUERY).
  - Byte1: Single byte with value 'Z', indicating a `ReadyForQuery` message
  - Int32: Length of the message in bytes, including self.
  - Byte1:
    - Indicates the current status of the database transaction
    - `I` if the backend is not in a transaction block
    - `T` if the backend is in a transaction block
    - `E` if the backend is in a failed transaction block

  #### Example

  ```go
  readyForQueryMessage := []byte{
    // byte representation of 'Z', indicating ReadyForQuery message
    90,

    // length of the message, including self
    0, 0, 0, 5,

    // byte representation of 'I', indicating the backend is not in a transaction block
    73,
  }
  ```

### Prepared Statements

- The working of Prepared Statements is very similar to the working of Extended Query.

#### Step 1: Prepare Statement

- When the `Prepare(q)` or `PrepareContext(ctx, q)` function is invoked, the following steps are performed to parse the SQL statement and create a prepared statement:
  - The frontend sends the `Parse` & `Sync` messages to the backend.
  - The backend replies with `ParseComplete` and `ReadyForQuery` messages.
  - These messages, along with formats, are already explained in the Extended Query approach.

#### Step 2: Invoke Statement Execution

- When `stmt.ExecContext(ctx, args...)` or `stmt.QueryContext(ctx, args...)` is invoked, the frontend sends the `Bind`, `Describe`, `Execute` and `Sync` messages sequentially to bind the query with parameter values, then execute the query, and return the result messages.
- Again, these messages, along with formats, are already explained in the Extended Query approach.

> [!NOTE]
> Here, we can easily see the benefit of having names for Prepared Statements. Suppose we have to execute the same SQL SELECT query, but with different parameter values depending on the use cases; we get the query parsed only once, but can bind it to different parameter values and execute it as many times as needed.

#### Step 3: Read the results

- The backend sends back:
  - a `BindComplete` message,
  - optionally a `ParameterDescription` message,
  - `NoData` message if the SQL query wasn't "supposed" to return any rows; otherwise a `RowDescription` and zero or more `DataRow` messages
  - `CommandComplete` message,
  - finally a `ReadyForQuery` message.
- Again, these messages, along with formats, are already explained in the Extended Query approach.

#### Step 4: Close the statement

- Once a prepared statement is no longer required, the frontend sends the `Close` and `Sync` messages to close the prepared statement and release the associated backend resources.
- Although not mandatory, it is a good practice to close prepared statements. Until explicitly closed, info about prepared statements is maintained at the backend as long as the connection is not terminated, causing resource consumption.

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-CLOSE).
  - Byte1: Single byte with value 'C', indicating a `Close` message
  - Int32: Length of the message in bytes, including self.
  - Byte1: 'S' to close a prepared statement; or 'P' to close a portal.
  - String: name of the prepared statement or destination portal to be closed, terminated by a null byte

  #### Example

  ```go
  closeMessage := []byte{
    // byte representation of 'C', indicating a Close message
    67,

    // length of the message, including self
    0, 0, 0, 7,

    // so the next 3 bytes contain the actual message

    // bytes representation of 'S' indicating a prepared statement
    83,

    // bytes representation of '1' - name of the prepared statement
    49,

    // the null byte, terminating the prepared statement name
    0,
  }
  ```

- Then, the frontend sends the `Sync` message, which is already explained multiple times.

- The backend sends the `CloseComplete` message:

  #### Message Format
  - Format Docs [here](https://www.postgresql.org/docs/current/protocol-message-formats.html#PROTOCOL-MESSAGE-FORMATS-CLOSECOMPLETE).
  - Byte1: Single byte with value '3', indicating a `CloseComplete` message
  - Int32: Length of the message in bytes, including self.

  #### Example

  ```go
  closeCompleteMessage := []byte{
    // byte representation of '3', indicating a CloseComplete message
    51,

    // length of the message, including self
    0, 0, 0, 4,

    // so, no more bytes follow
  }
  ```

- Then, the backend sends the `ReadyForQuery` message, which is already explained multiple times.
