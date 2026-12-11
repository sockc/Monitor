package main

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "errors"
 "fmt"
 "time"
)

// New nodes are identified by random, immutable IDs. User-facing labels are
// stored separately in node_metadata and never participate in authentication.
func createRandomNodeCredential(ctx context.Context, db *sql.DB)(string,string,error){
 for attempt:=0;attempt<8;attempt++{
  idBytes:=make([]byte,10)
  secretBytes:=make([]byte,32)
  if _,e:=rand.Read(idBytes);e!=nil{return "","",e}
  if _,e:=rand.Read(secretBytes);e!=nil{return "","",e}
  name:="n-"+hex.EncodeToString(idBytes)
  secret:=hex.EncodeToString(secretBytes)
  hash:=sha256.Sum256([]byte(secret))
  tx,e:=db.BeginTx(ctx,nil);if e!=nil{return "","",e}
  result,e:=tx.ExecContext(ctx,"INSERT OR IGNORE INTO agent_tokens(name,hash) VALUES(?,?)",name,hex.EncodeToString(hash[:]))
  if e!=nil{tx.Rollback();return "","",e}
  added,e:=result.RowsAffected()
  if e!=nil{tx.Rollback();return "","",e}
  if added==1{
   if e=appendManagementAuditTx(ctx,tx,name,"node_created",time.Now());e!=nil{tx.Rollback();return "","",e}
   if e=tx.Commit();e!=nil{return "","",e};return name,secret,nil
  }
  tx.Rollback()
 }
 return "","",fmt.Errorf("failed to allocate unique node ID")
}

// Rebinding is separate from editing metadata. It only rotates the secret for
// the selected immutable node identity, preserving history, location and plan.
func rotateNodeCredential(ctx context.Context,db *sql.DB,name string)(string,error){
 if !validNodeName(name){return "",fmt.Errorf("invalid node identity")}
 var existing string
 if e:=db.QueryRowContext(ctx,"SELECT hash FROM agent_tokens WHERE name=?",name).Scan(&existing);e!=nil&& !errors.Is(e,sql.ErrNoRows){return "",e}
 secretBytes:=make([]byte,32)
 if _,e:=rand.Read(secretBytes);e!=nil{return "",e}
 secret:=hex.EncodeToString(secretBytes)
 hash:=sha256.Sum256([]byte(secret))
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return "",e};defer tx.Rollback()
 _,e=tx.ExecContext(ctx,"INSERT INTO agent_tokens(name,hash) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET hash=excluded.hash",name,hex.EncodeToString(hash[:]))
 if e!=nil{return "",e}
 now:=time.Now()
 if e=cancelNodeOperations(ctx,tx,name,now);e!=nil{return "",e}
 // A rebind can attach a different machine to the same node identity.
 if e=closeBootCycleTx(ctx,tx,name,"credential_rebound");e!=nil{return "",e}
 if e=appendManagementAuditTx(ctx,tx,name,"node_credential_rotated",now);e!=nil{return "",e}
 if e=tx.Commit();e!=nil{return "",e}
 return secret,nil
}
