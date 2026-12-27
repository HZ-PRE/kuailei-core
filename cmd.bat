@echo off
set TAGS=with_gvisor,with_quic,with_ech,with_utls,with_clash_api
@REM set  TAGS=with_dhcp,with_low_memory,with_conntrack
go run --tags %TAGS% ./cli %*