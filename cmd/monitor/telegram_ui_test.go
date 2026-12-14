package main

import (
 "strings"
 "testing"
)
func TestTelegramUIContract(t *testing.T){
 for _,s:=range []string{"telegram-form","telegram-token","telegram-test","telegram-clear","telegram-deliveries","type=\"password\" id=\"telegram-token\""}{if !strings.Contains(dashboardHTML,s){t.Errorf("missing Telegram control: %s",s)}}
 for _,s:=range []string{"if(tab==='alerts'){loadTelegram()}","/api/v1/telegram","title.textContent=","telegramDirty","clear_token:true","$('telegram-token').value=''"}{if !strings.Contains(appJS,s){t.Errorf("missing Telegram behavior: %s",s)}}
}
