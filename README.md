# pond-copa-do-mundo

# Contexto
Esse projeto implementa a atividade ponderada de programação 3, do módulo 10 de Engenharia da Computação. 
A atividade é composta por uma WebAPI Rest, que trabalha com figurinhas da copa do munda.

# Implementação
Decidi utilizar a linguagem Golang, como proposta na ponderada.Fiz três grandes alterações:

## net/http
Diferente da documentação da ponderada, que pede a utilização do framework `Gin`, utilizei da biblioteca padrão do Go `net/http`. Essa decisão foi baseada na familiaredade técnica com o package utilizado, dessa forma consegui produzir melhor e mais rápido para a entrega da ponderada.

## Estrutura do projeto
Decidi também adotar uma outra arquitetura, diferente da Arquitetura em Camadas descrita na atividade, minha implementação usa do padrão:
1. Core - Nesse módulo ficam as configurações centrais das dependências externas do backend; Bancos de Dados, APIs, Filas, Serviços Cloud, etc...
2. Shared - Esse diretório é uma pasta compartilhada, as funções, structs, métodos que ficam aqui, são usadas no projeto inteiro. Ex.: `http_response` para respostas das rotas e `exception` para capturar e personalizar erros.
3. Data -  Contém os módulos de manipulação de dependências externas que persistem dados, como Models, Interfaces, Repositories, entre outros, ex.: Bancos de Dados, Buckets, Datawharehouses, etc... Obs.: Se o backend não depende de nenhum desses exemplos, o módulo `data` não precisa existir.
4. API - Aqui fica todo o contexto HTTP, desde a criação das rotas via interface, aos DTOs de cada rota. A implementação de arquivos diferentes, vem de uma filosofia de microserviços, esse backend de Stickers só pode executar ações no contexto de Stickers. Então não haveria a necessidade de tantas rotas a nível de precisar separar em pastas diferentes e agrupar as rotas em um arquivo só.
5. Pipeline - Nessa pasta fica toda a lógica da regra de negócios implementada, se parece muito com o Service da Arquitetura de Camadas. A única diferença real, é que quando a pipeline é muito grande, é separado dentro de uma outra pasta `./pipeline/<nome-da-pipeline>/steps/<nome-do-step>` pequenas etapas dentro do fluxo, como `encrypt_cpf`, `get_data_soccer_api`, `send_message_queue`, entre outros.

## Banco de Dados PostgreSQL
O banco de dados descrito na atividade é o MySQL, decidi usar o PostgreSQL por dois motivos. O primeiro é familiaredade com o banco de dados, e o segundo é pela facilidade de implementar via imagem Docker.

# Como a API completa a atividade
- Separar um sistema em camadas com responsabilidades distintas (Domain, Repository, Service, Handler): A API separa em camadas, porém com outra arquitetura, como descrito acima.
- Usar interfaces da linguagem escolhida para desacoplar camadas e habilitar testes unitários sem banco real (não precisam estar implementado): A camada de `data` implementa interfaces, seguindo o propósito D do SOLID (Dependence Inversion).
- Aplicar injeção de dependência manual via construtores: Feito no package `main`, que se comporta como o entrypoint da API. Injeta a implementação da interface de Sticker na camada `data`.
- Nomear erros de domínio e mapeá-los para status HTTP no handler: Erros mapeados com a interface personalizada, e a adições de função em `shared` para erros HTTP. Todos os erros conforme a documentação, para cada uma das rotas, está mapeado.
- Conectar um backend local a um banco de dados local (SQLite): Banco de dados conectado em rede interna do Docker; Imagem PostgreSQL rodando em docker-compose.
-  Todos os campos são obrigatórios — retornar erro com mensagem clara: Todas as rotas que recebem corpo da requisição, possuem DTOs personalizados, juntos de verificações e retornos explícitos.
- Date é preenchida automaticamente com time.Now() (ou equivalente) na criação — o cliente não pode definir ou alterar este campo: Data é definida pelo o ORM do Golang, `gorm`.
- Ao buscar ou deletar um ID inexistente, retornar 404 com corpo {"error": "figurinha não encontrado"}: Erro retornado corretamente nas rotas DELETE, GET /stickers/{id} e PUT /stickers/{id}.


# Como rodar?
Agradeça ao Docker!:
`docker compose up --build -d`

