package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"bybit/internal/app/service"
	"bybit/internal/domain/account"
	"bybit/internal/domain/funds"
	"bybit/internal/domain/ledger"
	"bybit/internal/port/repository"
	riskport "bybit/internal/port/risk"
)

type Server struct {
	service *service.AssetService
	mux     *http.ServeMux
}

// NewServer 创建 HTTP 接口层。
// 这一层只负责请求解析、响应封装和错误码转换，不承载业务规则。
func NewServer(assetService *service.AssetService) *Server {
	server := &Server{
		service: assetService,
		mux:     http.NewServeMux(),
	}
	server.routes()
	return server
}

// Handler 返回 HTTP 处理器，供 main 函数直接挂载。
func (s *Server) Handler() http.Handler {
	return s.mux
}

// routes 注册当前 MVP 暴露的接口。
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("POST /accounts", s.handleCreateAccount)
	s.mux.HandleFunc("GET /accounts/{user_id}/balances", s.handleListBalances)
	s.mux.HandleFunc("POST /deposits", s.handleDeposit)
	s.mux.HandleFunc("POST /transfers", s.handleTransfer)
	s.mux.HandleFunc("POST /withdrawals", s.handleApplyWithdraw)
	s.mux.HandleFunc("POST /withdrawals/{withdraw_id}/approve", s.handleApproveWithdraw)
	s.mux.HandleFunc("POST /withdrawals/{withdraw_id}/reject", s.handleRejectWithdraw)
	s.mux.HandleFunc("POST /airdrops", s.handleCreateAirdrop)
	s.mux.HandleFunc("POST /airdrops/{task_id}/execute", s.handleExecuteAirdrop)
	s.mux.HandleFunc("GET /ledger/{user_id}", s.handleListLedger)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var req service.CreateAccountInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	resp, err := s.service.CreateAccount(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleListBalances(w http.ResponseWriter, r *http.Request) {
	resp, err := s.service.ListBalances(r.Context(), r.PathValue("user_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeposit(w http.ResponseWriter, r *http.Request) {
	var req service.DepositInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	resp, err := s.service.CreditDeposit(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	var req service.TransferInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := s.service.Transfer(r.Context(), req); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func (s *Server) handleApplyWithdraw(w http.ResponseWriter, r *http.Request) {
	var req service.ApplyWithdrawInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	resp, err := s.service.ApplyWithdraw(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleApproveWithdraw(w http.ResponseWriter, r *http.Request) {
	var req service.ApproveWithdrawInput
	if err := decodeJSON(r, &req); err != nil && !errors.Is(err, errEmptyBody) {
		writeError(w, err)
		return
	}
	req.WithdrawID = r.PathValue("withdraw_id")
	resp, err := s.service.ApproveWithdraw(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleRejectWithdraw(w http.ResponseWriter, r *http.Request) {
	var req service.RejectWithdrawInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	req.WithdrawID = r.PathValue("withdraw_id")
	resp, err := s.service.RejectWithdraw(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleCreateAirdrop(w http.ResponseWriter, r *http.Request) {
	var req service.CreateAirdropInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	resp, err := s.service.CreateAirdropTask(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleExecuteAirdrop(w http.ResponseWriter, r *http.Request) {
	var req service.ExecuteAirdropInput
	if err := decodeJSON(r, &req); err != nil && !errors.Is(err, errEmptyBody) {
		writeError(w, err)
		return
	}
	req.TaskID = r.PathValue("task_id")
	resp, err := s.service.ExecuteAirdropBatch(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleListLedger(w http.ResponseWriter, r *http.Request) {
	resp, err := s.service.ListLedgerEntries(r.Context(), r.PathValue("user_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

var errEmptyBody = errors.New("empty body")

// decodeJSON 统一处理 JSON 请求体解析，并拒绝未知字段。
func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	if r.Body == nil {
		return errEmptyBody
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, http.ErrBodyNotAllowed) {
			return errEmptyBody
		}
		if err.Error() == "EOF" {
			return errEmptyBody
		}
		return err
	}
	return nil
}

// writeJSON 统一返回 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeError 把应用层和领域层错误映射成 HTTP 状态码。
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, service.ErrValidation):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrDuplicateRequest):
		status = http.StatusConflict
	case errors.Is(err, service.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, repository.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, account.ErrInsufficientAvailable):
		status = http.StatusConflict
	case errors.Is(err, account.ErrInsufficientFrozen):
		status = http.StatusConflict
	case errors.Is(err, funds.ErrInvalidStatus):
		status = http.StatusConflict
	case errors.Is(err, riskport.ErrPermissionDenied):
		status = http.StatusForbidden
	case errors.Is(err, errEmptyBody):
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

var _ = []any{
	(*account.AssetAccount)(nil),
	(*ledger.Entry)(nil),
	(*funds.WithdrawOrder)(nil),
}
