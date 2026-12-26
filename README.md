# fiapx-web

Front-end e autenticação da FIAP X, feitos com **Laravel for Go** (Go 1.27) e Inertia + React + TypeScript + Tailwind.

- Cadastro, login e logout com sessão (bcrypt, CSRF, limite de tentativas)
- Upload de até 10 vídeos por vez, validados pelo conteúdo (`video/*`)
- Listagem dos vídeos do usuário, com status atualizado a cada 4 s
- Download do `.zip` de frames em streaming

A regra de negócio dos vídeos fica no `fiapx-video-service`. O web assina um JWT de 5 minutos por requisição e conversa com ele pelo `httpclient` do framework.

Documentação completa da arquitetura: repositório `fiapx-docs`.

## Estrutura

```text
bootstrap/app.go        middleware, sessão, Inertia (auth.user compartilhado)
routes/web.go           rotas públicas, de visitante e autenticadas
handlers/sessions       login e logout
handlers/registrations  cadastro
handlers/videos         listagem e upload
handlers/downloads      download do zip
videos/                 cliente do video-service e emissão do JWT
resources/js/pages      Auth/Login, Auth/Register, Videos/Index
tests/feature           testes HTTP com Postgres e fake do httpclient
```

## Configuração

| Variável | Descrição |
| --- | --- |
| `APP_KEY` | Chave de criptografia (`./app key:generate --show`) |
| `DATABASE_URL` | Postgres `fiapx_web` |
| `VIDEO_SERVICE_URL` | URL do video-service |
| `VIDEO_SERVICE_JWT_SECRET` | Segredo compartilhado com o video-service |
| `VIDEO_SERVICE_JWT_ISSUER` | Emissor do token (`fiapx-web`) |

## Rodando

Pelo `fiapx-infra` (`docker compose up -d --build`), acesse http://localhost:8000.

Para desenvolver (com o Postgres e o video-service do compose rodando):

```bash
cp .env.example .env
laravel migrate
laravel dev
```

## Testes

```bash
make test       # testes de feature (precisa do Postgres)
make coverage   # gate de 80 %
make coverage-html   # relatório navegável em coverage.html
npm run check && npm run types:check
```

Cobertura: **83,8 %** (handlers, cliente do video-service e rotas).
