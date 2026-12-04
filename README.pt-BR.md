<div align="center">

# Antigravity Server

Uma segunda porta de entrada para o seu próprio Antigravity.  
Corrige a interface web mobile, mantém a interface fora do relay do Google e roda sozinho num Linux barato.

[![release](https://img.shields.io/github/v/release/AFSlayer/antigravity-server?style=flat-square&color=4f7cff)](https://github.com/AFSlayer/antigravity-server/releases/latest)
[![ci](https://img.shields.io/github/actions/workflow/status/AFSlayer/antigravity-server/ci.yml?branch=main&style=flat-square)](https://github.com/AFSlayer/antigravity-server/actions/workflows/ci.yml)
[![license](https://img.shields.io/badge/license-Apache--2.0-blue?style=flat-square)](LICENSE)

| Remoto oficial | O mesmo servidor, via `agy-server` |
| :---: | :---: |
| <img src="docs/assets/compare-official.png" width="380" alt="A lista de conversas num celular pela ponte remota oficial" /> | <img src="docs/assets/compare-agy.png" width="380" alt="A mesma lista via agy-server, com botão de nova conversa em cada projeto e menu kebab em cada linha" /> |
| Sem `+` nos projetos. Sem `⋮` nas conversas. | Nova conversa por projeto e excluir / renomear / fixar / arquivar por linha. |

<sub>Uma máquina Linux headless, duas portas de entrada, capturadas com minutos de diferença.</sub>

[English](README.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md) · [日本語](README.ja.md) · [Español](README.es.md)

</div>

---

## Por que Antigravity Server? (vs Ponte Remota Oficial)

O Google agora oferece uma ponte remota oficial em `antigravity.google.com`: entre com a mesma conta e você alcança todas as suas máquinas que estejam rodando o Antigravity com acesso remoto habilitado. **Chegar ao seu próprio agente pelo celular já não é algo que este projeto precise fornecer** — e um servidor Linux headless também aparece nessa lista.

O que a ponte oficial entrega ao seu celular é o bundle web de desktop, sem alterações. É aí que o `agy-server` se justifica: ele fica na frente do mesmo núcleo do Antigravity como uma **segunda porta direta** e reescreve esse bundle na saída, para que uma tela de toque consiga realmente usá-lo.

Os dois não são exclusivos. O `agy-server` apenas habilita a mesma configuração `remoteControlEnabled` que a ponte oficial usa, então uma máquina serve os dois ao mesmo tempo — use o endereço que preferir.

| | Remoto oficial (`antigravity.google.com`) | Antigravity Server (`agy-server`) |
| :--- | :--- | :--- |
| **Interface web mobile** | O bundle de desktop como está | **Mais de 100 patches de runtime** para toque |
| **Controle de conversas** | Sem excluir, fixar ou arquivar no celular | **Excluir, Renomear, Fixar e Arquivar** pelo menu kebab e pela barra de título |
| **Navegação de projetos** | Sem botão `(+)`; troca pelo input inferior | **Botão `(+)` restaurado** no cabeçalho dos projetos |
| **Ações de mensagem** | Desfazer e Copiar escondidos sob hover | **Desfazer (`↶`) e Copiar (`📋`)** sempre visíveis no toque |
| **Teclado no iOS e digitação** | Espaço vazio no Safe Area; tela pula ao focar; corrupção de composição IME ao teclar Enter | Fixa a barra superior, colapsa a Safe Area, adapta a altura, estabiliza modais de perguntas e protege a composição IME com nova linha nativa |
| **Upload de arquivos** | Limite de 1MB por RPC de texto | **Upload por streaming fragmentado** para logs, HARs e datasets grandes |
| **Caminho da conexão** | Retransmitido pelos servidores do Google | **Direto** — seu próprio domínio, LAN ou VPN |
| **Reconexão após reinício** | O reinício do servidor invalida o token CSRF, exigindo recarregamento manual da página | **Reconexão automática contínua** — Token CSRF persistente e tradução gRPC status 14 restauram a sessão sem recarregar |
| **Manutenção de memória** | A memória se acumula indefinidamente (~4GB+) em sessões longas | **Reinício diário na ociosidade** — Reinicia o servidor em janelas de ociosidade sem interromper o trabalho ativo |
| **Acesso sem conta Google** | Impossível — a conta é a porta | Sua própria senha (PBKDF2), sessões e rate-limiting |

---

## Início Rápido

### Opção 1: Servidor Linux / VPS na Nuvem (Recomendado)

Execute o Antigravity em uma instância Linux headless (Oracle Cloud Free Tier, AWS, DigitalOcean ou servidor caseiro):

```bash
curl -fsSL https://raw.githubusercontent.com/AFSlayer/antigravity-server/main/scripts/install.sh | bash
```

O instalador:
1. Solicita seu domínio (ex: `agy.example.com`) e o diretório do workspace.
2. Baixa o `language_server` diretamente do bucket oficial do Google (`storage.googleapis.com`).
3. Configura o Caddy para HTTPS automático, cria o serviço systemd e define a senha de acesso.

#### Autenticação com o Google
Ao acessar o servidor pela primeira vez:
- **Login Direto pela Web**: Acesse a interface no navegador, vá em **Settings** e faça login com sua conta Google.
- **Ou Copiar Token Existente (Opcional)**: Caso já tenha feito login no desktop local:
  ```bash
  scp ~/.gemini/jetski-standalone-oauth-token user@seu-servidor:~/.gemini/
  ```

---

### Modo Desktop Companion: não funciona mais

> [!WARNING]
> **O modo desktop companion não funciona mais.** Desde a 2.34.0, o aplicativo de desktop do Antigravity não compartilha com outros programas o token de acesso do seu servidor de linguagem e se atualiza sozinho, então o `agy-server` não consegue se conectar e a interface web fica em branco. Veja [#98](https://github.com/AFSlayer/antigravity-server/issues/98).
>
> Para usar no celular o Antigravity do seu desktop, use o acesso remoto oficial do Google em `antigravity.google.com`. Se quiser os patches para celular, rode o `agy-server` em um servidor, como na Opção 1.

---

## Configuração PWA Mobile (Adicionar à Tela de Início)

O Antigravity Server suporta o padrão Progressive Web App (PWA). Ao adicioná-lo à tela de início do smartphone, ele roda em **tela cheia sem barra de endereços**:

- **iOS (Safari)**: Toque em **Compartilhar (`⎋`)** → Selecione **Adicionar à Tela de Início**.
- **Android (Chrome)**: Toque no **Menu (`⋮`)** → Selecione **Instalar aplicativo** ou **Adicionar à tela inicial**.

No Android, o Chrome só o instala como aplicativo quando o servidor é aberto por HTTPS. Um atalho adicionado antes da v0.2.81 continua abrindo com a barra de endereço: remova-o e instale de novo.

> [!TIP]
> Executar como PWA garante que o patch de **ajuste 0px do teclado virtual** funcione com máxima suavidade.

---

## Principais Recursos

### ⚡ Patches de Interface para Mobile
- **Controles por Toque**: Botões Desfazer (`↶`) e Copiar (`📋`) permanentemente visíveis nos balões de mensagem.
- **Gerenciamento de Conversas**: Exclua conversas pela barra superior e fixe ou arquive pelo menu lateral.
- **Ajuste Preciso do Teclado**: Fixa a barra de navegação superior, reduz a Safe Area para 0px e adapta a altura da conversa.
- **Ancoragem de Rolagem e Proteção Superior**: Evita tempestades de requisições infinitas ao rolar para cima em conversas longas e preserva a posição de rolagem.

<div align="center">
<img src="docs/assets/demo.gif" width="320" alt="A interface web mobile com patches, num navegador de celular" />
</div>

---

### 📁 Upload de Arquivos Grandes por Streaming
Transfira arquivos pesados, logs e datasets diretamente para o workspace sem o limite de 1MB:

<div align="center">
<img src="docs/assets/upload.gif" width="560" alt="Demonstração do uploader por streaming" />
</div>

---

### 🖥️ Interface Web para Desktop e Tablet
Interface perfeitamente responsiva para navegadores de computadores e tablets:

<div align="center">
<img src="docs/assets/desktop.png" width="700" alt="Antigravity Web UI no navegador desktop" />
</div>

---

### 🔄 Atualizações Automáticas sem Quedas e Manutenção Diária de Memória
Em servidores Linux headless, o `agy-server` inclui serviço de atualização automática:
- Verifica diariamente novas versões oficiais do `language_server`.
- Substitui o binário de forma atômica e segura.
- **Reinício diário na ociosidade (Daily Idle Restart)**: Quando estiver atualizado, reinicia periodicamente o `language_server` em janelas de ociosidade (zero streams ativos e mais de 15 minutos sem tráfego) para liberar a memória acumulada. Se for detectado tráfego ativo, o reinício é adiado com segurança a cada 10 minutos.
- Verificação manual: execute `agy-server update`.

---

### 🔁 Reconexão Automática Contínua e Persistência de Sessão
Quando o servidor de linguagem reinicia (durante atualizações ou reinícios de serviço) ou ocorre uma breve queda de rede:
- **Token CSRF Persistente**: Mantém o mesmo token de autenticação após reinícios, evitando rejeições de sessões ativas.
- **Tradução de Protocolo gRPC-Web**: Converte falhas transitórias em `grpc-status: 14` (Unavailable) em vez de erro HTTP 502 HTML, permitindo que o fluxo de estado nativo do Antigravity se reconecte automaticamente em segundos sem recarregar a aba do navegador.
- **Fechamento Automático de Banners de Desconexão**: Oculta automaticamente o aviso "Lost connection" assim que a comunicação ativa com o servidor for restabelecida.
- **Guardião contra Travamento do Spinner**: Detecta se o WebKit mobile trava em streams HTTP/2 multiplexados e recupera a conexão após 30 segundos sem tráfego fetch nem WebSocket, evitando spinners infinitos sem interromper downloads pesados.
- **Transporte RPC por WebSocket**: Envia as RPCs de conversa e Cascade pela conexão `/connect-websocket` que o pacote já traz, em vez de usar streaming com fetch. O iOS Safari costuma parar streams fetch no meio da resposta, o que deixava a lista de conversas vazia ou um spinner girando sem fim. Não há retorno automático ao fetch. Para desativar em todos os clientes, inicie o servidor com `--disable-patch websocket-transport-default` ou defina `AGY_DISABLE_PATCHES=websocket-transport-default`. Para um único carregamento, abra a página com `?useWebSocket=false`.
- **Conexão WebSocket mais rápida**: O `agy-server` encerra por conta própria a conexão `/connect-websocket` e comprime o que envia ao navegador, porque o servidor de linguagem manda a lista inicial de conversas como JSON sem compressão, várias vezes maior que os mesmos dados por fetch. A página também abre essa conexão a partir do cabeçalho do documento enquanto o pacote ainda carrega, e a verificação de vida do pacote espera 30 segundos pela resposta ao ping em vez de 2, assim um link móvel lento não é mais derrubado no meio da transferência nem obrigado a baixar tudo de novo. O pacote com patches é preparado em segundo plano na inicialização para que o primeiro carregamento não precise esperá-lo. Para voltar à passagem direta do upgrade, inicie o servidor com `AGY_WS_RELAY=off` (também aceita `0`, `false`, `no`) ou passe `--no-ws-relay`. (A conexão antecipada e o relaxamento do liveness permanecem ativos; para desativar o transporte WebSocket por completo, use `--disable-patch websocket-transport-default`.)

---

### 📝 Editor Integrado de Regras e Habilidades
Gerencie as instruções do seu agente (`~/.gemini/GEMINI.md`, `~/.gemini/config/skills/`) e regras do projeto diretamente pela interface web:
- Acesse **Settings → Customizations**.
- Clique no botão **Edit** ao lado de regras ou habilidades para abrir o editor embutido.
- Clique em **Save** para salvar atomicamente no sistema de arquivos do host com efeito imediato.

---

### 🧩 Plugins personalizados
Carregue seu próprio JavaScript ou CSS na interface web, para um tema, uma fonte ou um pequeno ajuste, em qualquer dispositivo, inclusive no app de tela de início do iPhone, onde extensões do navegador não funcionam:
- Abra **Settings → Appearance → Custom Plugins** e toque em **Choose file** para escolher um arquivo `.js` ou `.css` no servidor. Também é possível digitar o caminho.
- O plugin fica vinculado a esse arquivo: edite-o e recarregue para ver a mudança. Se o arquivo sumir, é usada a cópia guardada em `~/.agy-remote/custom-plugins/`.
- Um arquivo que o agente pode alterar é copiado sem vínculo: um dentro da pasta de workspace do agy-server, definida com `--workspace-root` e por padrão `~/antigravity/workspace`, ou dentro das pastas do próprio agente `~/.gemini`, `~/.agents` e `~/.agent`, onde ele guarda notas e arquivos temporários. Adicione-o de novo para levar uma edição. Outras pastas em que o agente trabalha, como uma aberta só em uma conversa, não são cobertas, então não guarde plugins nelas.
- Um plugin de script pode rodar antes de o app desenhar qualquer coisa, então faça-o esperar pelos elementos que altera.
- Os plugins são os mesmos para todos os dispositivos conectados ao servidor. Desative-os ou remova-os na mesma seção; as mudanças valem ao recarregar.
- Se um plugin quebrar a página, abra-a com `?agy-safe=1` para não carregar nenhum e depois desative-o. O app de tela de início do iPhone não tem barra de endereço, então abra o endereço com `?agy-safe=1` no Safari; o app recebe a mudança ao recarregar. Sem a interface web, inicie o servidor com `--disable-patch custom-plugins-loader` ou remova o nome do plugin de `enabled` em `~/.agy-remote/custom-plugins/state.json`.

> [!CAUTION]
> Um plugin roda em todos os navegadores conectados ao servidor, com o mesmo acesso da interface web, que alcança o agente e seu terminal. Adicione apenas arquivos confiáveis.

> [!NOTE]
> Não são os plugins de agente do Antigravity nem os UI Plugins de Customizations. Extensões feitas para o app de desktop, como o agy-powertools, não são suportadas: o que depende do processo auxiliar do app de desktop ou da depuração do Chrome, como troca de conta, painéis de uso e proxies, não funciona pelo `agy-server`.

---

## Configuração de Proxy Reverso (Caddy / Nginx)

Para habilitar streaming em tempo real (SSE), WebSockets e uploads grandes, desative o buffer do proxy e repasse os upgrades de WebSocket. As RPCs principais de conversa da interface web passam por `/connect-websocket`, portanto o proxy reverso deve permitir os upgrades de WebSocket. O `agy-server` rejeita handshakes WebSocket cujo `Origin` não corresponde ao `Host` ou `X-Forwarded-Host` repassado, então mantenha esse cabeçalho. Se não for possível habilitar os upgrades, inicie o servidor com `--disable-patch websocket-transport-default`:

### Caddy
```caddyfile
agy.example.com {
    encode zstd gzip

    reverse_proxy 127.0.0.1:8765 {
        flush_interval -1
    }
}
```

### Nginx
```nginx
server {
    listen 443 ssl http2;
    server_name agy.example.com;

    client_max_body_size 0;

    location / {
        proxy_pass http://127.0.0.1:8765;
        proxy_http_version 1.1;

        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";

        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 86400s;

        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

> [!IMPORTANT]
> Configure `--trusted-proxies 127.0.0.1/32` (ou a variável `AGY_TRUSTED_PROXIES=127.0.0.1/32`) para que a proteção contra força bruta identifique o IP real do usuário.

---

## Patches de Experiência Mobile (UX)

O pacote web servido pelo Antigravity — seja pela ponte remota oficial ou pelo `agy-server` — é desenvolvido apenas para desktop. O `agy-server` reescreve o pacote dinamicamente em tempo real. O registro em [`internal/patches/registry.go`](internal/patches/registry.go) contém mais de 100 patches responsáveis por experiência ao toque, uploads, navegação, autenticação, estabilidade de conexão e invalidação de cache. Amostra de patches:

| Categoria | Comportamento do Pacote Desktop | Patch do agy-server |
| :--- | :--- | :--- |
| **Navegação** | Botão de nova conversa `(+)` omitido em telas móveis | Restaura o botão `(+)` de Nova Conversa ao lado de cada projeto |
| **Configurações e Customizações** | Aba Customizations removida do modal Settings no pacote web; inacessível no mobile sem barra lateral | Preserva a aba Customizations dentro do modal Settings no mobile e desktop |
| **Ações de Conversa** | Sem suporte para excluir, fixar ou arquivar no toque | Adiciona Excluir, Fixar e Arquivar ao menu kebab `⋮` e à barra de título |
| **Ações de Mensagem** | Botões desfazer e copiar ocultos sob estado hover | Exibe botões Desfazer (`↶`) e Copiar (`📋`) permanentemente no toque |
| **Teclado Virtual e Rolagem** | Viewport oscila e deixa vãos no iOS Safari; rolagem para o topo em conversas longas gera tempestade de requisições | Rastreamento de visualViewport, redução de Safe Area para 0px, layout travado, ancoragem de rolagem CSS e guardião contra requisições em cascata |
| **Envio de Arquivos** | Limite RPC de 1MB falha com logs ou datasets grandes | Envia arquivos de forma assíncrona para o disco via endpoint de streaming fragmentado |
| **Resposta ao Toque** | Atraso de toque de 300ms e zoom de toque duplo | Aplica `touch-action: manipulation` para resposta imediata ao toque |
| **Estabilidade de Conexão** | Banner "Lost connection" permanece após reconexão bem-sucedida; iOS Safari para streams fetch no meio da resposta e deixa listas vazias ou spinners girando | Usa por padrão o transporte RPC por WebSocket embutido no pacote, oculta avisos de desconexão após verificar pulso do servidor e recupera spinners travados (>30s sem tráfego de rede) via guardião cliente |
| **Comportamento de Entrada** | Enter mobile envia mensagem ou corrompe composição IME; navegação falha na presença de comandos slash | Preserva quebra de linha nativa, protege composição IME, restaura navegação para o início da linha (Cmd+Esquerda / Home) e por palavras (Ctrl+Esquerda), envia com Cmd/Ctrl+Enter |
| **Seleção de Modelo** | Tocar em um modelo fecha o menu imediatamente | Abre corretamente o submenu de esforço de raciocínio (reasoning effort) |
| **Janela de contexto** | Antes da 2.38 não há indicador de contexto no acesso remoto: até a 2.29 ele fica atrás de uma flag do Google, e da 2.30 à 2.37 o bundle web não o tem e esconde a configuração "Context and Quota Indicator" | Da 2.30 à 2.37, mostra um anel com a porcentagem ao lado do botão de envio; um toque mostra os tokens usados pelo prompt do sistema, pelas ferramentas e pela conversa, e o espaço livre. Ligado por padrão, com o interruptor no topo de Configurações > Appearance. A partir da 2.38 o indicador faz parte do Antigravity e estes patches não se aplicam, como explicado abaixo |

<p align="center"><img src="docs/assets/context-indicator.png" width="380" alt="O indicador de contexto ao lado do botão de envio em um celular, aberto: 123,3K de 256K tokens usados, com prompt do sistema, ferramentas, mensagens e espaço livre" /></p>

Os números são a estimativa do próprio servidor de linguagem na última chamada ao modelo, então o indicador aparece depois que a conversa recebe uma resposta e é atualizado a cada uma. Da 2.30 à 2.37, para escondê-lo, desligue **Configurações > Appearance > Context and Quota Indicator**; a escolha fica salva no navegador.

A partir da 2.38 o Antigravity desenha o indicador no mesmo lugar. Um toque mostra as instruções e ferramentas, a conversa, o espaço livre e a sua cota de modelos. Ele fica desligado até você ligar **Configurações > Appearance > Advanced Settings > Context and quota indicator**, e a escolha fica salva no servidor para todos os navegadores.

Execute `agy-server doctor` para verificar o status de todos os patches em relação ao pacote instalado.

---

## Comandos CLI

```
agy-server                      Modo desktop companion, que não funciona mais
agy-server serve                Executa como daemon em servidor headless
agy-server update               Verifica e atualiza o language_server oficial
agy-server doctor               Diagnostica o estado do sistema e patches
agy-server passwd [password]    Define ou altera a senha de acesso web
agy-server sessions [revoke]    Lista sessões ativas ou desconecta todos os aparelhos
agy-server config [flags]       Gerencia configurações em config.json
```

---

## Segurança

- **Proteção por senha**: As senhas são tratadas com hash unidirecional PBKDF2-SHA256 (200.000 iterações).
- **Tokens de sessão**: Tokens criptográficos aleatórios de 256 bits; apenas os hashes SHA-256 são persistidos em disco.
- **Normalização e persistência de CSRF**: Armazenado com permissões restritas do proprietário (`0600`) e injetado de forma transparente pelo proxy para evitar rejeições de sessões ativas após reinicializações.
- **Proteção contra força bruta**: 5 tentativas incorretas de login bloqueiam temporariamente o IP (de 5 a 30 minutos).
- **Isolamento de uploads**: O envio de arquivos é restrito estritamente ao diretório do projeto configurado; tentativas de path traversal (`../`) são bloqueadas.
- **Proxies de confiança**: Configure `--trusted-proxies` ao rodar atrás de Nginx, Caddy ou Cloudflare para impedir falsificação de cabeçalhos.
- **UIs de sidecars e relés de localhost**: UIs de sidecars, como o quadro do Swarm, são servidas em `/__agy/sidecar/` dentro de um sandbox de origem opaca, e `/__agy/api/loopback-fetch` e `/__agy/api/oauth-callback` retransmitem prévias de localhost e redirecionamentos OAuth. As três rotas exigem login. Os limites estão em [SECURITY.md](SECURITY.md).

---

## Licença

[Apache-2.0](LICENSE). Não afiliado nem endossado pelo Google. Consulte [DISCLAIMER.md](DISCLAIMER.md).
