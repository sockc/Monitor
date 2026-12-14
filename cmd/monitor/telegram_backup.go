package main

import (
 "context"
 "database/sql"
 "net/url"
 "os"
 "path/filepath"
)

// Only mutate the unpublished, private snapshot, never the live database.
// Compact into a fresh file after deletion so unused SQLite pages cannot
// carry the Bot token into a downloadable backup.
func sanitizeTelegramBackup(ctx context.Context,path string,now int64)error{
 private,e:=backupContainsTelegramSettings(ctx,path);if e!=nil||!private{return e}
 abs,e:=filepath.Abs(path);if e!=nil{return e}
 u:=url.URL{Scheme:"file",Path:filepath.ToSlash(abs),RawQuery:"mode=rw"}
 db,e:=sql.Open("sqlite",u.String());if e!=nil{return e}
 db.SetMaxOpenConns(1)
 defer db.Close()
 if _,e=db.ExecContext(ctx,"PRAGMA journal_mode=DELETE");e!=nil{return e}
 if _,e=db.ExecContext(ctx,"PRAGMA secure_delete=ON");e!=nil{return e}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"DELETE FROM telegram_settings");e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE telegram_deliveries SET state='cancelled',finished=? WHERE state='pending'",now);e!=nil{return e}
 if e=tx.Commit();e!=nil{return e}
 clean:=path+".sanitized"
 defer os.Remove(clean)
 if _,e=db.ExecContext(ctx,"VACUUM INTO ?",clean);e!=nil{return e}
 if e=db.Close();e!=nil{return e}
 if e=os.Chmod(clean,0600);e!=nil{return e}
 if e=backupQuickCheck(ctx,clean);e!=nil{return e}
 if private,e=backupContainsTelegramSettings(ctx,clean);e!=nil{return e}else if private{return errWebBackupInvalid}
 // The private staging directory is discarded on any failure.
 return os.Rename(clean,path)
}
