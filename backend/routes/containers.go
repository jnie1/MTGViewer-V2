package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jnie1/MTGViewer-V2/auth"
	"github.com/jnie1/MTGViewer-V2/cards"
	"github.com/jnie1/MTGViewer-V2/containers"
	"github.com/jnie1/MTGViewer-V2/transactions"
)

func fetchContainerPreviews(c *gin.Context) {
	ctx := c.Request.Context()
	result, err := containers.GetContainers(ctx)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func fetchContainer(c *gin.Context) {
	var params struct {
		ContainerId int `uri:"container" binding:"required"`
	}

	if err := c.ShouldBindUri(&params); err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	ctx := c.Request.Context()
	result, err := containers.GetContainer(ctx, params.ContainerId)
	if err != nil {
		c.AbortWithError(http.StatusNotFound, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func fetchContainerCards(c *gin.Context) {
	var params struct {
		ContainerId int `uri:"container" binding:"required"`
	}

	if err := c.ShouldBindUri(&params); err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	ctx := c.Request.Context()
	amounts, err := containers.GetAmounts(ctx, params.ContainerId)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if len(amounts) == 0 {
		c.JSON(http.StatusOK, []cards.CardAmount{})
		return
	}

	scryfallIds := cards.ToScryfallIds(amounts)
	matches, err := cards.FetchCollection(ctx, scryfallIds...)

	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	result, err := cards.JoinCardAmounts(matches, amounts)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func fetchCardLocations(c *gin.Context) {
	var params struct {
		ScryfallId uuid.UUID `uri:"scryfallId,parser=encoding.TextUnmarshaler" binding:"required"`
	}

	if err := c.ShouldBindUri(&params); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ctx := c.Request.Context()
	cardMatches, err := cards.FetchCollection(ctx, params.ScryfallId)

	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if len(cardMatches) != 1 {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	oracleIds := []uuid.UUID{cardMatches[0].OracleId}
	deposits, err := containers.SearchDepositsByOracleId(ctx, oracleIds)

	if err != nil {
		c.AbortWithError(http.StatusNotFound, err)
		return
	}

	containerIds := containers.ToContainerIds(deposits)
	boxes, err := containers.GetContainerPreviews(ctx, containerIds)

	if err != nil {
		c.AbortWithError(http.StatusNotFound, err)
		return
	}

	result, err := containers.JoinContainerDeposits(boxes, deposits)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func checkPrune(c *gin.Context) {
	var query struct {
		MaxCopies int     `form:"size" binding:"gte=0,required"`
		MinPrice  float64 `form:"price" binding:"gt=0.0,required"`
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ctx := c.Request.Context()
	excess, err := containers.FindExcessDeposits(ctx, query.MaxCopies)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ids := containers.ToContainerIds(excess)
	boxes, err := containers.GetContainerPreviews(ctx, ids)
	if err != nil {
		c.AbortWithError(http.StatusNotFound, err)
		return
	}
	scryfallIds := cards.ToScryfallIds(excess)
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

	changes := containers.TranslatePrune(excess, prices, query.MaxCopies, query.MinPrice)
	preview := containers.PreviewPrune(boxes, changes, matches, prices)

	c.JSON(http.StatusOK, preview)
}

func applyPrune(c *gin.Context) {
	var query struct {
		MaxCopies int     `form:"size" binding:"gte=0,required"`
		MinPrice  float64 `form:"price" binding:"gt=0.0,required"`
	}

	if err := c.ShouldBindQuery(&query); err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	ctx := c.Request.Context()
	excess, err := containers.FindExcessDeposits(ctx, query.MaxCopies)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	scryfallIds := cards.ToScryfallIds(excess)
	prices, err := cards.FetchPrices(ctx, query.MinPrice, scryfallIds...)

	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}

	changes := containers.TranslatePrune(excess, prices, query.MaxCopies, query.MinPrice)
	scryfalls := containers.ToScryfallAdditions(changes)

	if err := cards.InsertCards(ctx, scryfalls); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if err := containers.UpdateDeposits(ctx, changes); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	group, err := transactions.LogCollectionChanges(ctx, changes)
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, group)
}

func AddContainerRoutes(router gin.IRouter) {
	group := router.Group("/containers")
	group.GET("", fetchContainerPreviews)
	group.GET("/:container", fetchContainer)
	group.GET("/:container/cards", fetchContainerCards)
	group.GET("/locations/:scryfallId", fetchCardLocations)
	group.GET("/prune", auth.IsAuthorized, auth.IsAdmin, checkPrune)
	group.POST("/prune", auth.IsAuthorized, auth.IsAdmin, applyPrune)
}
