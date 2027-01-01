# files_case DIR : the five file server steps of the page, in order
files_case() {
  local d=$1
  wf "$d" files put list fetch done list2 clean list3
  mkdir -p "$d/out"; printf '%%PDF-1.4 test\n' > "$d/out/report.pdf"
  cat > "$d/resources/put.yaml" <<'Y'
actionId: put
component:
  name: file_server_put
  with:
    files: [out/report.pdf]
    to: reports/
Y
  cat > "$d/resources/list.yaml" <<'Y'
actionId: list
flow:
  requires: [put]
component:
  name: file_server_list
  with:
    path: reports/*.pdf
Y
  cat > "$d/resources/fetch.yaml" <<'Y'
actionId: fetch
flow:
  requires: [list]
component:
  name: file_server_get
  with:
    path: reports/*.pdf
    save_to: inbox
Y
  cat > "$d/resources/done.yaml" <<'Y'
actionId: done
flow:
  requires: [fetch]
component:
  name: file_server_move
  with:
    path: reports/report.pdf
    to: done/
Y
  cat > "$d/resources/list2.yaml" <<'Y'
actionId: list2
flow:
  requires: [done]
component:
  name: file_server_list
  with:
    recursive: true
Y
  cat > "$d/resources/clean.yaml" <<'Y'
actionId: clean
flow:
  requires: [list2]
component:
  name: file_server_delete
  with:
    path: done/*
Y
  cat > "$d/resources/list3.yaml" <<'Y'
actionId: list3
flow:
  requires: [clean]
component:
  name: file_server_list
  with:
    recursive: true
Y
}
