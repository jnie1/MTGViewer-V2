package routes

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jnie1/MTGViewer-V2/auth"
	"github.com/jnie1/MTGViewer-V2/cards"
	"github.com/jnie1/MTGViewer-V2/containers"
	"github.com/jnie1/MTGViewer-V2/transactions"
)

func fetchCollection(c *gin.Context) {
	var query struct {
		ScryfallIds []uuid.UUID `form:"cards,parser=encoding.TextUnmarshaler"`
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	if len(query.ScryfallIds) == 0 {
		c.JSON(http.StatusOK, []cards.Card{})
		return
	}

	ctx := c.Request.Context()
	result, err := cards.FetchCollection(ctx, query.ScryfallIds...)

	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func fetchCard(c *gin.Context) {
	var params struct {
		ScryfallId uuid.UUID `uri:"card,parser=encoding.TextUnmarshaler" binding:"required"`
	}

	if err := c.ShouldBindUri(&params); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ctx := c.Request.Context()
	matches, err := cards.FetchCollection(ctx, params.ScryfallId)

	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if len(matches) != 1 {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	c.JSON(http.StatusOK, matches[0])
}

func fetchRandomCard(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := cards.FetchRandomCard(ctx)

	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func importCards(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	if file.Size >= 5_000_000 {
		c.AbortWithError(http.StatusBadRequest, multipart.ErrMessageTooLarge)
		return
	}

	ctx := c.Request.Context()
	requests, err := containers.ParseCardRequests(ctx, file)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	allocations, err := containers.GetAllocations(ctx)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	changes, err := containers.GetContainerAdditions(requests, allocations)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	inserting := containers.ToScryfallAdditions(changes)
	if err := cards.InsertCards(ctx, inserting); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if err := containers.UpdateDeposits(ctx, changes); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	result, err := transactions.LogCollectionChanges(ctx, changes)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func pruneUpload(c *gin.Context) {
	var query struct {
		MaxCopies int     `form:"size" binding:"gte=0,required"`
		MinPrice  float64 `form:"price" binding:"gt=0.0,required"`
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ctx := c.Request.Context()
	requests, err := containers.ParseCardRequests(ctx, file)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	scryfallIds := cards.ToScryfallIds(requests)
	matches, err := cards.FetchCollection(ctx, scryfallIds...)

	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	prices, err := cards.FetchPrices(ctx, query.MinPrice, scryfallIds...)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	kept := containers.PruneRequests(requests, matches, prices, query.MaxCopies, query.MinPrice)
	result, err := os.CreateTemp("", "card-*.txt")

	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	defer os.Remove(result.Name())
	defer result.Close()

	if err := containers.WriteCardRequests(result, kept, matches); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if _, err := result.Seek(0, io.SeekStart); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	info, err := result.Stat()
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.DataFromReader(http.StatusOK, info.Size(), "text/plain", result, map[string]string{
		"Content-Disposition": fmt.Sprintf("attachment: filename=\"%s.txt\"", filepath.Base(file.Filename)),
	})
}

func withdrawCards(c *gin.Context) {
	var withdrawals containers.ContainerWithdrawals
	if err := c.ShouldBindJSON(&withdrawals); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ctx := c.Request.Context()
	if err := containers.ResolveIdentifiers(ctx, withdrawals); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	scryfallIds := containers.FindScryfallIds(withdrawals)
	deposits, err := containers.SearchDeposits(ctx, scryfallIds)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	changes, err := containers.ValidateCardWithdrawals(withdrawals, deposits)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	if err := containers.UpdateDeposits(ctx, changes); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	result, err := transactions.LogCollectionChanges(ctx, changes)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if err := cards.CleanupCards(ctx); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func searchCards(c *gin.Context) {
	var query struct {
		CardQuery string `form:"q" binding:"required"`
		Page      int    `form:"page,default=1"`
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ctx := c.Request.Context()
	cardPage, err := cards.SearchCards(ctx, query.CardQuery, query.Page)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if len(cardPage.Cards) == 0 {
		c.JSON(http.StatusOK, cards.SearchCardPage{})
		return
	}

	oracleIds := make(uuid.UUIDs, len(cardPage.Cards))
	for i, card := range cardPage.Cards {
		oracleIds[i] = card.OracleId
	}

	cardMatches, err := containers.SearchDepositsByOracleId(ctx, oracleIds)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	result := cards.SearchCardPage{
		Page:    cardPage.Page,
		HasMore: cardPage.HasMore,
		Cards:   containers.FilterCards(cardPage.Cards, cardMatches),
	}

	c.JSON(http.StatusOK, result)
}

func insertLogCards(c *gin.Context) {
	ctx := c.Request.Context()
	ids, err := cards.GetLogScryfallIds(ctx)

	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if len(ids) == 0 {
		c.Status(http.StatusOK)
		return
	}

	matches, err := cards.FetchCollection(ctx, ids...)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if len(matches) == 0 {
		c.Status(http.StatusInternalServerError)
		return
	}

	objs := make([]cards.ScryfallOracleObj, len(matches))
	for i, card := range matches {
		objs[i] = cards.ScryfallOracleObj{ScryfallId: card.ScryfallId, OracleId: card.OracleId}
	}

	if err := cards.InsertCards(ctx, objs); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.Status(http.StatusOK)
}

func AddCardRoutes(router gin.IRouter) {
	group := router.Group("/cards")
	group.GET("/", fetchCollection)
	group.GET("/:card", fetchCard)
	group.GET("/search", searchCards)
	group.GET("/random", fetchRandomCard)
	group.POST("/withdraw", auth.IsAuthorized, withdrawCards)
	group.POST("/import", auth.IsAuthorized, auth.IsAdmin, importCards)
	group.POST("/preprune", auth.IsAuthorized, auth.IsAdmin, pruneUpload)
	group.POST("/backfill", auth.IsAuthorized, auth.IsAdmin, insertLogCards)
}
