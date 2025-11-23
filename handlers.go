package main

import (
    "encoding/json"
    "net/http"
    "errors"
)

func writeError(w http.ResponseWriter, code string, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := ErrorResponse{
		Error: ErrorBody{
			Code: code,
			Message: message,
		},
	}

	_ = json.NewEncoder(w).Encode(resp)
}

type TeamResponse struct {
    Team *Team `json:"team"`
}

type UserResponse struct {
    User *User `json:"user"`
}

type PullRequestResponse struct {
    PR *PullRequest `json:"user"`
}

type PullRequestMergeRequest struct {
    PullRequestID string `json:"pull_request_id"`
}

type PullRequestReassignRequest struct {
    PullRequestID string `json:"pull_request_id"`
    OldUserID string `json:"old_user_id"`
}

func addTeamHandler(w http.ResponseWriter, r *http.Request) {
    var team Team
    if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
        writeError(w, ErrBadRequest, "invalid json", http.StatusBadRequest)
        return
    }

    if team.TeamName == ""  || len(team.Members) == 0 {
		writeError(w, ErrBadRequest, "missing required fields", http.StatusBadRequest)
		return
	}

    if err := teamStore.CreateTeam(&team); err != nil {
        switch {
		case errors.Is(err, ErrStoreTeamExists):
			writeError(w, ErrTeamExists, "team_name already exists", http.StatusConflict)
		default:
			writeError(w, ErrInternal, "internal error", http.StatusInternalServerError)
		}
		return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(TeamResponse{Team: &team})
}

func getTeamHandler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    if name == "" {
        writeError(w, ErrBadRequest, "name is required", http.StatusBadRequest)
        return
    }

    team, err := teamStore.TeamGet(name)

    if err != nil {
        switch {
		case errors.Is(err, ErrStoreTeamNotFound):
			writeError(w, ErrNotFound, "team not found", http.StatusNotFound)
		default:
			writeError(w, ErrInternal, "internal error", http.StatusInternalServerError)
		}
		return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    _ = json.NewEncoder(w).Encode(TeamResponse{Team: team})
}

func UserSetIsActiveHandler(w http.ResponseWriter, r *http.Request) {
    var userRequest SetUserIsActiveRequest
    if err := json.NewDecoder(r.Body).Decode(&userRequest); err != nil {
        writeError(w, ErrBadRequest, "invalid json", http.StatusBadRequest)
        return
    }

    if userRequest.UserID == "" {
        writeError(w, ErrBadRequest, "missing required fields", http.StatusBadRequest)
        return
    }

    user, err := teamStore.UserSetIsActive(&userRequest)
    if err != nil {
        switch {
		case errors.Is(err, ErrStoreUserNotFound):
			writeError(w, ErrNotFound, "user not found", http.StatusNotFound)
		default:
			writeError(w, ErrInternal, "internal error", http.StatusInternalServerError)
		}
		return
    }


    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    _ = json.NewEncoder(w).Encode(UserResponse{User: user})
}

func CreatePullRequest(w http.ResponseWriter, r *http.Request) {
    var pr PullRequestShort
    if err := json.NewDecoder(r.Body).Decode(&pr); err != nil {
        writeError(w, ErrBadRequest, "invalid json", http.StatusBadRequest)
        return
    }

    if pr.PullRequestID == "" || pr.PullRequestName == "" || pr.AuthorID == "" {
		writeError(w, ErrBadRequest, "missing required fields", http.StatusBadRequest)
		return
	}

    newPR, err := teamStore.PullRequestCreate(&pr)
    if err != nil {
        switch {
        case errors.Is(err, ErrStorePRExists):
            writeError(w, ErrPRExists, "PR id already exists", http.StatusConflict)

        case errors.Is(err, ErrStoreAuthorOrTeamNF):
            writeError(w, ErrNotFound, "author or team not found", http.StatusNotFound)
        default:
			writeError(w, ErrInternal, "internal error", http.StatusInternalServerError)
		}
		return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(PullRequestResponse{PR: newPR})
}

func MergePullRequestHandler(w http.ResponseWriter, r *http.Request) {
    var req PullRequestMergeRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, ErrBadRequest, "invalid json", http.StatusBadRequest)
        return
    }

    if req.PullRequestID == "" {
        writeError(w, ErrBadRequest, "pull_request_id is required", http.StatusBadRequest)
        return
    }

    pr, err := teamStore.PullRequestMerge(req.PullRequestID)
    if err != nil {
        switch {
        case errors.Is(err, ErrStorePRNotFound):
            writeError(w, ErrNotFound, "pull request not found", http.StatusNotFound)
        default:
            writeError(w, ErrInternal, "internal error", http.StatusInternalServerError)
        }
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    _ = json.NewEncoder(w).Encode(PullRequestResponse{PR: pr})
}

func ReassignPullRequestHandler(w http.ResponseWriter, r *http.Request) {
    var req PullRequestReassignRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, ErrBadRequest, "invalid json", http.StatusBadRequest)
        return
    }

    if req.PullRequestID == "" || req.OldUserID == "" {
        writeError(w, ErrBadRequest, "missing required fields", http.StatusBadRequest)
        return
    }

    pr, new_reviewer_id, err := teamStore.PullRequestReassign(req.PullRequestID, req.OldUserID)
    if err != nil {
        switch {
        case errors.Is(err, ErrStorePRUserNotFound):
            writeError(w, ErrNotFound, "pull request or user not found", http.StatusNotFound)
        case errors.Is(err, ErrStorePRWasMerged):
            writeError(w, ErrPRMerged, "cannot reassign on merged PR", http.StatusConflict)
        case errors.Is(err, ErrStorePRReviewerNotAssigned):
            writeError(w, ErrNotAssigned, "reviewer is not assigned to this PR", http.StatusConflict)
        case errors.Is(err, ErrStorePRNoCandidate):
            writeError(w, ErrNoCandidate, "no active replacement candidate in team", http.StatusConflict)
        default:
            writeError(w, ErrInternal, "internal error", http.StatusInternalServerError)
        }
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    _ = json.NewEncoder(w).Encode(struct {
        PR *PullRequest `json:"pr"`
        ReplacedBy string `json:"replaced_by"`
    }{
        PR: pr,
        ReplacedBy: new_reviewer_id,
    })
}

func GetReviewHandler(w http.ResponseWriter, r *http.Request) {
    UserID := r.URL.Query().Get("user_id")
    if UserID == "" {
        writeError(w, ErrBadRequest, "user_id is required", http.StatusBadRequest)
        return
    }

    prs, err := teamStore.GetReview(UserID)
    if err != nil {
        writeError(w, ErrInternal, "internal error", http.StatusInternalServerError)
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    _ = json.NewEncoder(w).Encode(struct {
        UserID string `json:"user_id"`
        PullRequests []*PullRequestShort `json:"pull_requests"`
    }{
        UserID: UserID,
        PullRequests: prs,
    })
}