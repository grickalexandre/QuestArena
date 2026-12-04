package seed

import (
	"context"
	"strings"

	"github.com/questarena/questarena/internal/store"
)

const (
	paginacaoQuizPrefix = "seed-node-supabase-paginacao-"
	paginacaoTitle      = "Quest 13 — Node + Supabase: paginação, filtro e busca"
	paginacaoDesc       = "20 objetivas (1 min 30 s): grid dinâmico do projeto meu-node-supabase — sentinela, fetch, query string, ilike, ordenação e fluxo Tela → API → Banco → Tela. Valor total 10,0 (20 × 0,5)."
)

func paginacaoPack() pack {
	return pack{
		idPrefix:  paginacaoQuizPrefix,
		title:     paginacaoTitle,
		desc:      paginacaoDesc,
		questions: paginacaoQuestions(),
	}
}

// EnsurePaginacaoQuiz cria o quiz de paginação Node+Supabase se o professor ainda não o tiver.
func EnsurePaginacaoQuiz(ctx context.Context, st store.Store, teacherID string) error {
	return paginacaoPack().ensure(ctx, st, teacherID)
}

// IsPaginacaoSeedQuiz reports whether a quiz was created by this seed pack.
func IsPaginacaoSeedQuiz(quizID string) bool {
	return strings.HasPrefix(quizID, paginacaoQuizPrefix)
}

func pagMC(text string, options []string, correct int) draftQuestion {
	return draftQuestion{
		text:         text,
		options:      options,
		correctIndex: correct,
		timeLimitSec: timeLimitOneMinThirty,
	}
}

func paginacaoQuestions() []draftQuestion {
	return []draftQuestion{
		pagMC(
			"alunosPedido incrementa em buscas que recomeçam; a resposta só desenha se pedido === alunosPedido. Isso é um padrão de:",
			[]string{
				"Proteção contra race: descartar response stale de um fetch anterior.",
				"Validação de CORS.",
				"Transação ACID no PostgreSQL iniciada no browser.",
				"Cache HTTP 304.",
			},
			0,
		),
		pagMC(
			"Com filtroCurso.value vazio, o fetch usa base /alunos. Com um curso selecionado, usa /cursos/${id}/alunos. Qual leitura está correta?",
			[]string{
				"A segunda rota exige método PUT.",
				"A segunda rota só altera a nuvem no HTML; o path permanece /alunos.",
				"São só aliases: o Express trata as duas rotas de forma idêntica, sem cursoId.",
				"A segunda rota passa o cursoId para listarAlunosDoCurso / eq('curso_id'), mantendo paginação na query.",
			},
			3,
		),
		pagMC(
			"range(inicio, inicio + limite − 1) com inicio=0 e limite=5. Por que “− 1”?",
			[]string{
				"Porque o total da lista é limite − 1.",
				"Porque range no Supabase é inclusivo nos dois extremos; (0,4) são 5 índices.",
				"Porque o JavaScript não aceita range(0,5).",
				"Porque o Express remove sempre o último registro.",
			},
			1,
		),
		pagMC(
			"Em listarAlunosPaginado, o termo limpo vira consulta.or(`nome.ilike.%…%,ra.ilike.%…%`). O que isso expressa em SQL/PostgREST?",
			[]string{
				"Igualdade exata (nome = termo AND ra = termo).",
				"Apenas range, sem predicado WHERE.",
				"Contém (pattern), case-insensitive, em nome OU ra.",
				"Ordenação por nome na foreignTable cursos.",
			},
			2,
		),
		pagMC(
			"Com temCurso e temBusca verdadeiros, a API deve combinar eq(curso_id) e or(ilike…). O resultado esperado é a interseção dos critérios:",
			[]string{
				"Só o curso; busca só altera a nuvem.",
				"União: ou do curso ou da busca, nunca os dois.",
				"Alunos do curso filtrado que também satisfazem a busca textual.",
				"Só a busca; o curso é ignorado no supabase.js.",
			},
			2,
		),
		pagMC(
			"atualizarFiltrosAtivos monta a nuvem com nomeCursoDoFiltro(), não com o value do select. Por quê?",
			[]string{
				"Porque o value é o id; a UX deve exibir a palavra filtrada (nome da option).",
				"Porque o id não existe na tabela cursos.",
				"Porque o servidor rejeita curso_id numérico.",
				"Porque a nuvem só aceita texto vindo do CSS.",
			},
			0,
		),
		pagMC(
			"Sobre a divisão de responsabilidades, qual afirmação está INCORRETA?",
			[]string{
				"supabase.js aplica eq, or/ilike, order e range sobre a tabela alunos.",
				"server.js lê a query (lerPagina / lerBusca / lerOrdenacao) e serializa o JSON.",
				"app.js monta URLSearchParams (inicio, limite, busca, ordem, direcao) e atualiza o DOM.",
				"style.css calcula o OFFSET SQL e assina o JWT do Supabase.",
			},
			3,
		),
		pagMC(
			"A resposta paginada do servidor traz, entre outros, alunos e total. O status “Mostrando 5 de 103” usa esses valores. Conceitualmente:",
			[]string{
				"Ambos vêm do CSS e não da API.",
				"5 é quantos já foram acumulados na UI; 103 é o total do critério atual (count exact no Supabase).",
				"5 é o id do curso; 103 é o RA.",
				"5 é o count(*) do banco sem filtro; 103 é o limite da query.",
			},
			1,
		),
		pagMC(
			"listarAlunos(true) no início retorna cedo se alunosCarregando || !alunosTemMais. Qual problema isso evita?",
			[]string{
				"Disparar fetches paralelos de “próxima página” ou pedir além do fim da lista.",
				"Cancelar o RLS do Supabase.",
				"Impedir o uso de URLSearchParams.",
				"Bloquear o filtro de curso para sempre.",
			},
			0,
		),
		pagMC(
			"ordenarPorColuna: se alunosOrdem === coluna, alterna alunosDirecao; senão define a nova coluna com asc. Depois atualizarCabecalhosOrdem e listarAlunos(false). No segundo clique na mesma coluna:",
			[]string{
				"Remove ordem da query e mantém o DOM intacto.",
				"Ordena só no cliente com Array.sort, sem novo fetch.",
				"A URL ganha ordem/direcao invertida e a lista reinicia no offset 0.",
				"Chama listarAlunos(true) para não perder as linhas já carregadas na ordem antiga.",
			},
			2,
		),
		pagMC(
			"Quando alunosInicio >= alunosTotal (após desenhar a última fatia), alunosTemMais fica false e o status indica fim. pedirMaisSeVisivel, nesse estado:",
			[]string{
				"Troca a rota para POST /cursos.",
				"Continua chamando listarAlunos(true) em loop.",
				"Reinicia automaticamente em inicio=0.",
				"Não pede nova página, porque a guarda !alunosTemMais encerra o fluxo.",
			},
			3,
		),
		pagMC(
			"No grid dinâmico, a tela não faz um único SELECT de todos os alunos. Ela pagina com início/limite (ex.: ALUNOS_POR_PAGINA = 5). Qual é o principal ganho técnico?",
			[]string{
				"Reduz payload e tempo de renderização no DOM, e habilita carregar sob demanda na rolagem.",
				"Torna desnecessário o status “Mostrando X de Y”.",
				"Substitui o Express pelo acesso direto do browser ao PostgreSQL.",
				"Impede o uso de foreign key entre alunos e cursos.",
			},
			0,
		),
		pagMC(
			"Com ordem=nome&direcao=asc ativos, a rolagem pede inicio=5, depois 10… Os parâmetros ordem/direcao nas próximas levas devem:",
			[]string{
				"Virar sempre direcao=desc na segunda leva.",
				"Repetir-se em cada fetch; a paginação preserva o mesmo critério de ORDER BY.",
				"Ser convertidos em body JSON no POST.",
				"Ser omitidos; só a primeira página é ordenada.",
			},
			1,
		),
		pagMC(
			"Trocar #filtro-curso, confirmar pesquisa ou clicar em th-ordem chama listarAlunos(false). Por que false (e não true)?",
			[]string{
				"Porque false ignora a query string busca/ordem.",
				"Porque o critério mudou: zera estado (início), limpa/recria o tbody e refaz o fetch do offset 0.",
				"Porque false não usa fetch, só o localStorage.",
				"Porque true só existe no server.js.",
			},
			1,
		),
		pagMC(
			"No finally de listarAlunos, chama-se pedirMaisSeVisivel(). Em viewport alto, a 1ª página não preenche a tela. Qual efeito observado?",
			[]string{
				"Deadlock no Event Loop.",
				"O limite passa a 103 permanentemente.",
				"O Express responde 500 até o usuário rolar.",
				"Encadeamento automático de outra leva (ex.: 10 linhas) sem scroll manual — sentinela já visível.",
			},
			3,
		),
		pagMC(
			"Digitar em #busca-aluno sem submit NÃO altera alunosBusca. O critério só entra após pesquisarAlunos. Qual afirmação técnica é verdadeira?",
			[]string{
				"O input dispara input event que já seta ?busca= a cada tecla.",
				"alunosBusca só é atualizado no submit; aí atualizarFiltrosAtivos + listarAlunos(false) enviam params.set('busca', …).",
				"busca é lida exclusivamente do localStorage.",
				"A busca vive só no placeholder do HTML.",
			},
			1,
		),
		pagMC(
			"O browser faz fetch para localhost:3000; supabase.js roda no Node. Qual fronteira de segurança/arquitetura vale?",
			[]string{
				"Credenciais do Supabase ficam no backend; o cliente só consome a API Express.",
				"server.js não participa de GET /alunos.",
				"O frontend pode usar a service_role key desde que esconda no CSS.",
				"index.html abre socket direto no PostgreSQL na porta 5432.",
			},
			0,
		),
		pagMC(
			"limparBusca zera o input e alunosBusca, chama atualizarFiltrosAtivos e listarAlunos(false). Efeito na próxima request:",
			[]string{
				"Só esconde a nuvem; o tbody permanece com o filtro antigo até F5.",
				"Usa DELETE /alunos.",
				"Mantém ?busca= antigo para não perder o histórico.",
				"Omite o parâmetro busca (se não houver texto) e reconsulta do início 0.",
			},
			3,
		),
		pagMC(
			"Em termos de query string, início e limite correspondem semanticamente a:",
			[]string{
				"LIMIT apenas; OFFSET não existe nesse projeto.",
				"Status HTTP 200 e 400.",
				"OFFSET (início) e LIMIT (limite), materializados no Supabase via range inclusivo.",
				"Chave primária e foreign key.",
			},
			2,
		),
		pagMC(
			"A div #sentinela-alunos fica após o tbody. O app.js usa getBoundingClientRect no scroll. Qual condição dispara listarAlunos(true)?",
			[]string{
				"Quando alunosCarregando é true e alunosTemMais é false.",
				"Quando a sentinela entra na área visível (com folga), há mais itens e não há fetch em andamento.",
				"Quando o usuário pressiona Enter no campo de busca.",
				"Quando o CSS .rolagem-status muda de cor.",
			},
			1,
		),
	}
}
