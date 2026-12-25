github.com/ncruces/go-sqlite3 v0.37.0 (tests removed), two changes:
conn.go Xgo_progress_handler yields every 1024th call instead of every 16th.
vfs/file.go evalSymlinks keeps a Windows path that goes through a junction instead of failing.
