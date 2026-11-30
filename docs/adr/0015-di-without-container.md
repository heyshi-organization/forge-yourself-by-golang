# ADR-0015: DI コンテナを使わず、Functional Options と手書きの組み立てにする

- 状態: 採用
- 日付: 2026-11-30

## 決定

- 依存はコンストラクタの引数で受け取る。必須のもの(Store・Provisioner)は位置引数、省略できるもの(時計・ID・ログ・リース)は Functional Options
- 具体的な実装を作るのは `internal/app.Build` だけ(Composition Root)。テストでは `app.Overrides` で差し替える
- インターフェースは使う側で定義する(`service.Provisioner`・`httpapi.Service`)。`store.Store` だけは、2つの実装と契約テストが共有するので `store` パッケージに置く

## 採らなかった案

google/wire・uber/fx: 依存が多い大きなアプリでは有効だが、この規模では手書きの方が読みやすく、何が何に依存しているかがコードで分かる。課題09の発展課題で比べる。
