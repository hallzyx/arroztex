#!/bin/sh
# Requires the release commits in the local clone and a Linux build environment.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export ARROZTEX_HISTORY_FIXTURES="$tmp/databases"
mkdir "$ARROZTEX_HISTORY_FIXTURES"
for spec in \
  04:bbc8f664bfda8bef1d786dfb7e244e4d270ab005 \
  05:c6a1c5dd3df2054696ea9a9751ed36ac9440d1d8 \
  06:4b25062c80dbcbd5be5a09b230fda4246b64aa25 \
  07:5f4df8f84afc431e6d3f363eb0b9893889384428 \
  08:70f54905f7bfa4ded24614ef3d48b3ba3f536699
do
  version=${spec%:*}
  sha=${spec#*:}
  git archive --format=tar -o "$tmp/release.tar" "$sha"
  mkdir "$tmp/$version"
  (
    cd "$tmp/$version"
    tar xf "$tmp/release.tar"
    cat > produce_test.go <<'GO'
package main
import("testing";"os";"path/filepath")
func TestProduceHistory(t *testing.T){
 a:=new(App)
 a.store.dir=filepath.Join(os.Getenv("ARROZTEX_HISTORY_FIXTURES"),os.Getenv("FIXTURE_VERSION"))
 defer a.store.close()
 id,e:=a.SaveWorkspace(0,"Synthetic");if e!=nil{t.Fatal(e)}
 before,after:=a.Demo(),a.RecheckDemo()
 meta:=ReviewMeta{Done:[]int{0},Annotations:[]Annotation{{Index:1,Note:"practice"}}}
GO
    if [ "$version" != 04 ];then
      echo 'meta.Evidence=[]Evidence{{Stage:1,Checked:true,Note:"verified"}}' >>produce_test.go
    fi
    cat >>produce_test.go <<'GO'
 if e=a.SaveReview(id,after.Key,before.Key,meta);e!=nil{t.Fatal(e)}
GO
    case "$version" in
      06|07|08)
        cat >>produce_test.go <<'GO'
 v,e:=a.PreviewCopy(true,"en");if e!=nil{t.Fatal(e)}
 result,e:=a.approveCopy(v.Ticket,func(string)(string,error){return filepath.Join(t.TempDir(),"copy.txt"),nil})
 if e!=nil{t.Fatal(e)}
 if e=a.SaveReview(id,result.After.Key,result.Before.Key,ReviewMeta{CopyNote:"private copy"});e!=nil{t.Fatal(e)}
GO
        ;;
    esac
    if [ "$version" = 08 ];then
      cat >>produce_test.go <<'GO'
 pack,e:=a.PreviewPack(true,"en");if e!=nil{t.Fatal(e)}
 if _,e=a.ChangePack("activate","",pack.Ticket,pack.Digest);e!=nil{t.Fatal(e)}
GO
    fi
    echo '}' >> produce_test.go
    echo "Writing synthetic data with $sha"
    FIXTURE_VERSION="$version" go test -count=1 -tags webkit2_41 -run '^TestProduceHistory$' .
  )
done
go test -count=1 -tags webkit2_41 -run '^TestReleaseDatabases$' -v .
