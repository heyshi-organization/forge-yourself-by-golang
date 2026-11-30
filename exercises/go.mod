// このディレクトリの受け入れテストは、単体ではビルドしない。
// go run ./scripts/exercise が、starter/(または reference/)のパッケージに -overlay で重ねて実行する。
// この go.mod は、ルートのモジュール(scripts/)の go vet ./... などから exercises/ を外すための区切り。
module example.com/rps-exercises

go 1.27.0
