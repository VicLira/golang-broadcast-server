# broadcast-server

Mais um grande passo no aprendizado em GO. Dessa vez Servidor BroadCast em Go que permite comunicação em tempo real entre múltiplos clients. Cada client possui um nome como identificação, e toda mensagem enviada é distribuída instantaneamente para todos os clientes conectados.



---
![Banner com demonstração do projeto](./img/go-broadcast-server-banner.png)

---

## Funcionalidades

* Cria uma conexão `Server` ou `Client`
* Cada client possui identificação por nome
* Utiliza conexão WebSocket para atualizar todos os clients em tempo real
* Fecha conexão a partir do comando `/quit`

---

## Passo a passo

1. **Clonar o repositório**

```bash
git clone https://github.com/VicLira/golang-broadcast-server.git
cd broadcast-server
```

2. **Compilar projeto**

```bash
go build -o broadcast-server
```

3. **Rodar Server**

```bash
./broadcast-server start
```

* Esperado: `Servidor WebSocket iniciado na porta 8080`

4. **Conectar um client (CLI)**

```bash
./broadcast-server connect
```

* Esperado: `Digite seu nome:`
* A partir daqui já pode digitar seu nome, enter, e mandar mensagens.

5. **Fechar conexão**

```bash
/quit
```

* Esperado: `Servidor desconectado`

## Observações

* Mensagens enviadas por um client chegam instantaneamente a todos os outros clientes conectados.
* Suporte a múltiplos clients e encerramento seguro via `/quit`.
* Resolução do [projeto](https://roadmap.sh/projects/broadcast-server) do site roadmap.sh.