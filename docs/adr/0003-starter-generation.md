# ADR-0003: starter の生成と受け入れテストの仕組み

- 状態: 採用
- 日付: 2026-11-30

## 背景

TS版と同じく、完成形(reference)と学習者のコード(starter)を分け、同じ受け入れテストを両方に当てたい。Go には次の制約がある。

- パッケージ単位でコンパイルするので、**1つでも未定義の型・関数があると、そのパッケージ(と、それを import するすべて)がコンパイルできない**
- 同じテストを、別のディレクトリのパッケージに当てる仕組みが標準には無い

## 選択肢(受け入れテスト)

| 案 | 内容 | 評価 |
|---|---|---|
| A. テストを starter にコピーする | 実行のたびにファイルを置く | 学習者のファイルと混ざる・消し忘れ |
| B. build タグで実装を切り替える | テストが import する先を、タグでエイリアスする | すべての型と関数にエイリアスが要る |
| C. **`go test -overlay` + 同じモジュール名** | starter と reference を同じモジュール名(`example.com/rps`)にし、テストを overlay で「そこにあるもの」として重ねる | ファイルを置かない。import パスがどちらでも同じ |

## 決定

- **C を採用**。`exercises/exNN/*.go` の1行目の `//forge:target <dir>` で対象のパッケージを決め、`scripts/exercise` が overlay を作って `go test -C <starter|reference>` を実行する
- 対象のパッケージにもともとある `_test.go` は、overlay で隠す(名前の衝突を避ける)
- macOS の一時ディレクトリのようなシンボリックリンクのパスでは overlay が黙って無視されるので、パスを `EvalSymlinks` で解決し、テストが1つも動かなかったら失敗にする
- **型とシグネチャは用意し、関数の中身を書かせる**。未実装の箇所は `panic(notimpl.Ex("NN"))`(戻り値があっても `return` が要らない)
- starter は reference から `scripts/genstarter` で生成する。印 `// @starter-begin exNN` … `// @starter-else` … `//| …` … `// @starter-end` で置き換え、使われなくなった import を消す
- CI で `genstarter -check`(starter が最新)・`exercise -verify`(完成形で全部通る)・`exercise -check-order`(課題 N は課題 N までの実装で通り、N-1 までの実装では失敗する)を確かめる

## 結果

- starter は常にコンパイルできる。未実装の関数を呼ぶと panic する(受け入れテストの出力に「未実装です: 課題NN」と出る)
- TS版のように「型を自分で定義する」課題は作れない。代わりに、型の設計の選択肢を課題文で比べる(課題01)
- starter と reference を `go.work` で同時に開けない(同じモジュール名のため)
