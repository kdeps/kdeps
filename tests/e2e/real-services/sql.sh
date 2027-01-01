# sql_case DIR DDL : make a table, add a row with $1 $2, read it with ? and with :1
sql_case() {
  local d=$1 ddl=$2
  wf "$d" sqlcase make add read read2
  cat > "$d/resources/make.yaml" <<Y
actionId: make
component:
  name: sql
  with:
    connectionName: main
    query: "$ddl"
Y
  cat > "$d/resources/add.yaml" <<'Y'
actionId: add
flow:
  requires: [make]
component:
  name: sql
  with:
    connectionName: main
    query: "INSERT INTO orders (item, quantity) VALUES ($1, $2)"
    params: ["pen", 2]
Y
  cat > "$d/resources/read.yaml" <<'Y'
actionId: read
flow:
  requires: [add]
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT id, item, quantity FROM orders WHERE item = ? AND quantity >= ?"
    params: ["pen", 1]
Y
  cat > "$d/resources/read2.yaml" <<'Y'
actionId: read2
flow:
  requires: [read]
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT item FROM orders WHERE quantity = :1"
    params: [2]
    format: row
Y
}
