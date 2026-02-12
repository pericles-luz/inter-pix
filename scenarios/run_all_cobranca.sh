#!/bin/bash

# Script para executar todos os cenários de Pix Cobrança
# Uso: ./run_all_cobranca.sh

set -e  # Para na primeira falha

# Cores para output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Contadores
PASSED=0
FAILED=0
TOTAL=0

# Delay entre cenários (em segundos) - evita rate limit
DELAY=2

echo "========================================="
echo "  Executor de Cenários - Pix Cobrança"
echo "========================================="
echo ""

# Verifica se .env existe
if [ ! -f "../.env" ]; then
    echo -e "${RED}✗ Erro: Arquivo .env não encontrado no diretório raiz${NC}"
    echo ""
    echo "Por favor, configure o arquivo .env antes de executar os cenários."
    echo "Consulte ../SETUP.md para instruções."
    exit 1
fi

echo -e "${GREEN}✓${NC} Arquivo .env encontrado"
echo ""

# Lista de cenários em ordem
SCENARIOS=(
    "01_create_simple"
    "02_create_with_txid"
    "03_get_charge"
    "04_list_charges_pagination"
    "05_update_charge"
    "06_cancel_charge"
    "07_complete_workflow"
    "08_error_invalid_data"
    "09_error_not_found"
    "10_with_additional_info"
)

echo "Cenários a executar: ${#SCENARIOS[@]}"
echo ""

# Executa cada cenário
for SCENARIO in "${SCENARIOS[@]}"; do
    TOTAL=$((TOTAL + 1))

    echo "─────────────────────────────────────────"
    echo -e "${BLUE}Executando:${NC} $SCENARIO"
    echo "─────────────────────────────────────────"

    cd "cobranca/$SCENARIO"

    # Executa o cenário
    if go run main.go; then
        PASSED=$((PASSED + 1))
        echo ""
        echo -e "${GREEN}✓ Passou:${NC} $SCENARIO"
    else
        FAILED=$((FAILED + 1))
        echo ""
        echo -e "${RED}✗ Falhou:${NC} $SCENARIO"
    fi

    cd ../..

    echo ""

    # Delay para evitar rate limit (exceto no último)
    if [ "$TOTAL" -lt "${#SCENARIOS[@]}" ]; then
        echo -e "${YELLOW}Aguardando $DELAY segundos...${NC}"
        sleep $DELAY
        echo ""
    fi
done

# Sumário final
echo "========================================="
echo "           SUMÁRIO DE EXECUÇÃO"
echo "========================================="
echo ""
echo -e "${GREEN}✓ Passou:${NC}  $PASSED"
echo -e "${RED}✗ Falhou:${NC}  $FAILED"
echo -e "${BLUE}Total:${NC}     $TOTAL"
echo ""
echo "========================================="

# Exit code baseado em falhas
if [ "$FAILED" -eq 0 ]; then
    echo -e "${GREEN}Todos os cenários passaram!${NC}"
    exit 0
else
    echo -e "${RED}Alguns cenários falharam.${NC}"
    exit 1
fi
