package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

// TipoDato representa los tipos de datos en el sistema contable
type TipoDato string

const (
	Monetario  TipoDato = "Monetario"
	Porcentaje TipoDato = "Porcentaje"
	Entero     TipoDato = "Entero"
	Booleano   TipoDato = "Booleano"
)

// Expresion representa un valor con su tipo
type Expresion struct {
	Valor interface{}
	Tipo  TipoDato
}

type Solicitud struct {
	TipoA     string `json:"tipoA"`
	ValorA    string `json:"valorA"`
	Operacion string `json:"operacion"`
	TipoB     string `json:"tipoB"`
	ValorB    string `json:"valorB"`
}

type Respuesta struct {
	Resultado string `json:"resultado"`
	Tipo      string `json:"tipo"`
	Error     string `json:"error"`
	Valido    bool   `json:"valido"`
}

func parsearExpresion(valor string, tipo string) (Expresion, error) {
	switch TipoDato(tipo) {
	case Monetario, Porcentaje:
		v, err := strconv.ParseFloat(valor, 64)
		if err != nil {
			return Expresion{}, fmt.Errorf("valor inválido para tipo %s: %s", tipo, valor)
		}
		return Expresion{Valor: v, Tipo: TipoDato(tipo)}, nil
	case Entero:
		v, err := strconv.Atoi(valor)
		if err != nil {
			return Expresion{}, fmt.Errorf("valor inválido para tipo Entero: %s", valor)
		}
		return Expresion{Valor: v, Tipo: Entero}, nil
	case Booleano:
		v, err := strconv.ParseBool(valor)
		if err != nil {
			return Expresion{}, fmt.Errorf("valor inválido para tipo Booleano: use true o false")
		}
		return Expresion{Valor: v, Tipo: Booleano}, nil
	}
	return Expresion{}, fmt.Errorf("tipo desconocido: %s", tipo)
}

func verificarSuma(a, b Expresion) (Expresion, error) {
	if a.Tipo != b.Tipo {
		return Expresion{}, errors.New(
			fmt.Sprintf("ERROR SEMÁNTICO: No se puede sumar tipo '%s' con tipo '%s'. Se requiere conversión previa.", a.Tipo, b.Tipo),
		)
	}
	if a.Tipo == Booleano {
		return Expresion{}, errors.New("ERROR SEMÁNTICO: El tipo 'Booleano' no soporta la operación de suma.")
	}
	switch a.Tipo {
	case Monetario, Porcentaje:
		return Expresion{Valor: a.Valor.(float64) + b.Valor.(float64), Tipo: a.Tipo}, nil
	case Entero:
		return Expresion{Valor: a.Valor.(int) + b.Valor.(int), Tipo: Entero}, nil
	}
	return Expresion{}, errors.New("ERROR SEMÁNTICO: Tipos incompatibles para suma.")
}

func verificarResta(a, b Expresion) (Expresion, error) {
	if a.Tipo != b.Tipo {
		return Expresion{}, errors.New(
			fmt.Sprintf("ERROR SEMÁNTICO: No se puede restar tipo '%s' con tipo '%s'. Se requiere conversión previa.", a.Tipo, b.Tipo),
		)
	}
	if a.Tipo == Booleano {
		return Expresion{}, errors.New("ERROR SEMÁNTICO: El tipo 'Booleano' no soporta la operación de resta.")
	}
	switch a.Tipo {
	case Monetario, Porcentaje:
		return Expresion{Valor: a.Valor.(float64) - b.Valor.(float64), Tipo: a.Tipo}, nil
	case Entero:
		return Expresion{Valor: a.Valor.(int) - b.Valor.(int), Tipo: Entero}, nil
	}
	return Expresion{}, errors.New("ERROR SEMÁNTICO: Tipos incompatibles para resta.")
}

func verificarMultiplicacion(a, b Expresion) (Expresion, error) {
	if a.Tipo == Monetario && b.Tipo == Porcentaje {
		resultado := a.Valor.(float64) * (b.Valor.(float64) / 100)
		return Expresion{Valor: resultado, Tipo: Monetario}, nil
	}
	if a.Tipo == Booleano || b.Tipo == Booleano {
		return Expresion{}, errors.New("ERROR SEMÁNTICO: El tipo 'Booleano' no es válido en operaciones aritméticas.")
	}
	if a.Tipo != b.Tipo {
		return Expresion{}, errors.New(
			fmt.Sprintf("ERROR SEMÁNTICO: No se puede multiplicar tipo '%s' con tipo '%s'.", a.Tipo, b.Tipo),
		)
	}
	return Expresion{Valor: a.Valor.(float64) * b.Valor.(float64), Tipo: a.Tipo}, nil
}

func verificarOperadorLogico(a Expresion, op string) (Expresion, error) {
	if a.Tipo != Booleano {
		return Expresion{}, errors.New(
			fmt.Sprintf("ERROR SEMÁNTICO: El operador '%s' no puede aplicarse al tipo '%s'. Solo es válido para tipo 'Booleano'.", op, a.Tipo),
		)
	}
	val := a.Valor.(bool)
	if op == "NOT" {
		return Expresion{Valor: !val, Tipo: Booleano}, nil
	}
	return Expresion{Valor: val, Tipo: Booleano}, nil
}

func verificarHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var sol Solicitud
	if err := json.NewDecoder(r.Body).Decode(&sol); err != nil {
		json.NewEncoder(w).Encode(Respuesta{Error: "Error al leer la solicitud.", Valido: false})
		return
	}

	expA, err := parsearExpresion(sol.ValorA, sol.TipoA)
	if err != nil {
		json.NewEncoder(w).Encode(Respuesta{Error: err.Error(), Valido: false})
		return
	}

	var res Expresion

	switch sol.Operacion {
	case "+":
		expB, err := parsearExpresion(sol.ValorB, sol.TipoB)
		if err != nil {
			json.NewEncoder(w).Encode(Respuesta{Error: err.Error(), Valido: false})
			return
		}
		res, err = verificarSuma(expA, expB)
	case "-":
		expB, err := parsearExpresion(sol.ValorB, sol.TipoB)
		if err != nil {
			json.NewEncoder(w).Encode(Respuesta{Error: err.Error(), Valido: false})
			return
		}
		res, err = verificarResta(expA, expB)
	case "*":
		expB, err := parsearExpresion(sol.ValorB, sol.TipoB)
		if err != nil {
			json.NewEncoder(w).Encode(Respuesta{Error: err.Error(), Valido: false})
			return
		}
		res, err = verificarMultiplicacion(expA, expB)
	case "NOT":
		res, err = verificarOperadorLogico(expA, "NOT")
	default:
		json.NewEncoder(w).Encode(Respuesta{Error: "Operación desconocida: " + sol.Operacion, Valido: false})
		return
	}

	if err != nil {
		json.NewEncoder(w).Encode(Respuesta{Error: err.Error(), Valido: false})
		return
	}

	json.NewEncoder(w).Encode(Respuesta{
		Resultado: fmt.Sprintf("%v", res.Valor),
		Tipo:      string(res.Tipo),
		Valido:    true,
	})
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
<title>Comprobacion de Tipos en Expresiones</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: 'Segoe UI', sans-serif; background: #0f172a; color: #e2e8f0; min-height: 100vh; display: flex; flex-direction: column; align-items: center; padding: 30px 16px; }
  h1 { font-size: 1.6rem; font-weight: 700; color: #38bdf8; margin-bottom: 4px; text-align: center; }
  .subtitle { font-size: 0.85rem; color: #94a3b8; margin-bottom: 28px; text-align: center; }
  .card { background: #1e293b; border: 1px solid #334155; border-radius: 14px; padding: 28px; width: 100%; max-width: 620px; }
  .section-title { font-size: 0.75rem; font-weight: 600; color: #64748b; text-transform: uppercase; letter-spacing: 0.08em; margin-bottom: 10px; }
  .row { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
  .field { display: flex; flex-direction: column; flex: 1; min-width: 120px; }
  label { font-size: 0.78rem; color: #94a3b8; margin-bottom: 5px; }
  input, select { background: #0f172a; border: 1px solid #334155; border-radius: 8px; color: #e2e8f0; padding: 9px 12px; font-size: 0.9rem; outline: none; transition: border-color 0.2s; width: 100%; }
  input:focus, select:focus { border-color: #38bdf8; }
  select option { background: #1e293b; }
  .op-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; margin-bottom: 12px; }
  .op-btn { background: #0f172a; border: 1px solid #334155; border-radius: 8px; color: #94a3b8; padding: 10px; font-size: 1rem; cursor: pointer; transition: all 0.2s; text-align: center; }
  .op-btn:hover { border-color: #38bdf8; color: #38bdf8; }
  .op-btn.selected { background: #0ea5e9; border-color: #0ea5e9; color: #fff; font-weight: 700; }
  .btn-verificar { width: 100%; background: #0ea5e9; color: #fff; border: none; border-radius: 8px; padding: 12px; font-size: 1rem; font-weight: 600; cursor: pointer; transition: background 0.2s; margin-top: 4px; }
  .btn-verificar:hover { background: #38bdf8; }
  .result-box { margin-top: 20px; border-radius: 10px; padding: 16px 20px; font-size: 0.92rem; display: none; }
  .result-ok { background: #052e16; border: 1px solid #16a34a; color: #86efac; }
  .result-err { background: #2d0a0a; border: 1px solid #dc2626; color: #fca5a5; }
  .result-label { font-size: 0.72rem; font-weight: 700; text-transform: uppercase; letter-spacing: 0.1em; margin-bottom: 6px; }
  .result-value { font-size: 1.05rem; font-weight: 600; }
  .result-type { font-size: 0.78rem; margin-top: 4px; opacity: 0.75; }
  .divider { border: none; border-top: 1px solid #334155; margin: 20px 0; }
  .history-item { background: #0f172a; border-radius: 8px; padding: 10px 14px; margin-bottom: 8px; font-size: 0.82rem; border-left: 3px solid #334155; }
  .history-item.ok { border-left-color: #16a34a; }
  .history-item.err { border-left-color: #dc2626; }
  .history-expr { color: #94a3b8; }
  .history-res { font-weight: 600; margin-top: 2px; }
  .not-note { font-size: 0.75rem; color: #64748b; margin-bottom: 14px; display: none; }
</style>
</head>
<body>
<h1>Comprobacion de Tipos en Expresiones</h1>
<p class="subtitle">Modulo de Analisis Semantico Contable &mdash; Go</p>

<div class="card">
  <p class="section-title">Operando A</p>
  <div class="row">
    <div class="field">
      <label>Tipo</label>
      <select id="tipoA">
        <option value="Monetario">Monetario</option>
        <option value="Porcentaje">Porcentaje</option>
        <option value="Entero">Entero</option>
        <option value="Booleano">Booleano</option>
      </select>
    </div>
    <div class="field">
      <label>Valor</label>
      <input id="valorA" type="text" placeholder="ej. 5000"/>
    </div>
  </div>

  <p class="section-title">Operacion</p>
  <div class="op-grid">
    <div class="op-btn selected" onclick="selOp(this, '+')">+</div>
    <div class="op-btn" onclick="selOp(this, '-')">-</div>
    <div class="op-btn" onclick="selOp(this, '*')">x</div>
    <div class="op-btn" onclick="selOp(this, 'NOT')">NOT</div>
  </div>
  <p class="not-note" id="notNote">Nota: NOT solo usa el Operando A</p>

  <p class="section-title">Operando B</p>
  <div class="row" id="rowB">
    <div class="field">
      <label>Tipo</label>
      <select id="tipoB">
        <option value="Monetario">Monetario</option>
        <option value="Porcentaje">Porcentaje</option>
        <option value="Entero">Entero</option>
        <option value="Booleano">Booleano</option>
      </select>
    </div>
    <div class="field">
      <label>Valor</label>
      <input id="valorB" type="text" placeholder="ej. 1500"/>
    </div>
  </div>

  <button class="btn-verificar" onclick="verificar()">Verificar expresion</button>

  <div id="resultado" class="result-box">
    <div class="result-label" id="resLabel"></div>
    <div class="result-value" id="resValue"></div>
    <div class="result-type" id="resTipo"></div>
  </div>

  <hr class="divider"/>
  <p class="section-title">Historial de operaciones</p>
  <div id="history"><p style="color:#475569;font-size:0.8rem;">Sin operaciones aun.</p></div>
</div>

<script>
let operacion = '+';

function selOp(el, op) {
  document.querySelectorAll('.op-btn').forEach(b => b.classList.remove('selected'));
  el.classList.add('selected');
  operacion = op;
  const isNot = op === 'NOT';
  document.getElementById('rowB').style.opacity = isNot ? '0.3' : '1';
  document.getElementById('rowB').style.pointerEvents = isNot ? 'none' : 'auto';
  document.getElementById('notNote').style.display = isNot ? 'block' : 'none';
}

async function verificar() {
  const tipoA = document.getElementById('tipoA').value;
  const valorA = document.getElementById('valorA').value.trim();
  const tipoB = document.getElementById('tipoB').value;
  const valorB = document.getElementById('valorB').value.trim();

  if (!valorA) { alert('Ingresa el valor del Operando A'); return; }

  const body = { tipoA, valorA, operacion, tipoB, valorB: valorB || '0' };

  const res = await fetch('/verificar', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body)
  });
  const data = await res.json();

  const box = document.getElementById('resultado');
  box.style.display = 'block';
  box.className = 'result-box ' + (data.valido ? 'result-ok' : 'result-err');
  document.getElementById('resLabel').textContent = data.valido ? 'Operacion valida' : 'Error semantico';
  document.getElementById('resValue').textContent = data.valido ? 'Resultado: ' + data.resultado : data.error;
  document.getElementById('resTipo').textContent = data.valido ? 'Tipo resultante: ' + data.tipo : '';

  const hist = document.getElementById('history');
  if (hist.querySelector('p')) hist.innerHTML = '';
  const expr = operacion === 'NOT'
    ? 'NOT (' + tipoA + ': ' + valorA + ')'
    : '(' + tipoA + ': ' + valorA + ') ' + operacion + ' (' + tipoB + ': ' + valorB + ')';
  const item = document.createElement('div');
  item.className = 'history-item ' + (data.valido ? 'ok' : 'err');
  item.innerHTML = '<div class="history-expr">' + expr + '</div>'
    + '<div class="history-res">' + (data.valido ? 'OK: ' + data.resultado + ' (' + data.tipo + ')' : 'ERROR: ' + data.error) + '</div>';
  hist.prepend(item);
}
</script>
</body>
</html>`)
}

func main() {
	puerto := "8080"
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/verificar", verificarHandler)
	fmt.Println("==============================================")
	fmt.Println("  Sistema de Comprobacion de Tipos en Go")
	fmt.Println("  Servidor corriendo en http://localhost:" + puerto)
	fmt.Println("  Presiona Ctrl+C para detener")
	fmt.Println("==============================================")
	http.ListenAndServe(":"+puerto, nil)
}
