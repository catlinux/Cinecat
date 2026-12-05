package library

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"sort"
)

type homeCounts struct {
	Movies   int64 `json:"movies"`
	Episodes int64 `json:"episodes"`
	Series   int64 `json:"series"`
}

type homeListEntry struct {
	Kind   string         `json:"kind"`
	Item   *mediaItemDTO  `json:"item,omitempty"`
	Series *seriesListDTO `json:"series,omitempty"`
}

type homeResponse struct {
	Continue        []mediaItemDTO  `json:"continue"`
	NextUp          []mediaItemDTO  `json:"next_up"`
	RecentMovies    []mediaItemDTO  `json:"recent_movies"`
	RecentlyWatched []mediaItemDTO  `json:"recently_watched"`
	RecentSeries    []seriesListDTO `json:"recent_series"`
	Watchlist       []homeListEntry `json:"watchlist"`
	Favorites       []homeListEntry `json:"favorites"`
	HasClips        bool            `json:"has_clips"`
	HasMusic        bool            `json:"has_music"`
	Counts          homeCounts      `json:"counts"`
}

func (a *API) handleHome(w http.ResponseWriter, r *http.Request) {
	user, ok := sessionUserFromRequest(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "falta el token de sesión")
		return
	}
	access := accessFromRequest(r)
	hiddenRows, err := a.hiddenPortalRows(r.Context(), user.ID)
	if err != nil {
		log.Printf("library: leer filas ocultas del portal: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	continueItems, err := queryHomeItems(r.Context(), a.db, `
		WITH latest_watched AS (
			SELECT mi.series_id AS watched_series_id, MAX(ws.watched_at) AS watched_at
			  FROM media_items mi
			  JOIN watch_state ws
			    ON ws.media_item_id = mi.id AND ws.user_id = ?
			 WHERE mi.series_id IS NOT NULL
			   AND `+access.Clause("mi")+`
			 GROUP BY mi.series_id
		),
		ranked_progress AS (
			SELECT pp.media_item_id AS media_item_id,
			       row_number() OVER (
			           PARTITION BY mi.series_id
			           ORDER BY pp.updated_at DESC, mi.id DESC
			       ) AS rn
			  FROM playback_progress pp
			  JOIN media_items mi ON mi.id = pp.media_item_id
			 WHERE pp.user_id = ?
			   AND mi.series_id IS NOT NULL
			   AND `+access.Clause("mi")+`
		)
		SELECT `+mediaItemColumns+watchedColumn+progressColumn+itemListColumns+`
		  FROM media_items
		  JOIN playback_progress pp
		    ON pp.media_item_id = media_items.id AND pp.user_id = ?
		  LEFT JOIN watch_state ws
		    ON ws.media_item_id = media_items.id AND ws.user_id = ?
		  LEFT JOIN latest_watched lw
		    ON lw.watched_series_id = media_items.series_id
		  LEFT JOIN ranked_progress rp
		    ON rp.media_item_id = media_items.id
		 WHERE media_items.kind IN ('movie', 'episode')
		   AND `+access.Clause("media_items")+`
		   AND (
		         media_items.kind = 'movie'
		         OR media_items.series_id IS NULL
		         OR (rp.rn = 1 AND pp.updated_at >= COALESCE(lw.watched_at, ''))
		       )
		 ORDER BY pp.updated_at DESC, media_items.id DESC
		 LIMIT 20`, user.ID, user.ID, user.ID, user.ID, user.ID, user.ID)
	if err != nil {
		log.Printf("library: listar continuar viendo: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	recentMovies, err := queryHomeItems(r.Context(), a.db, `
		SELECT `+mediaItemColumns+watchedColumn+progressColumn+itemListColumns+`
		  FROM media_items
		  LEFT JOIN watch_state ws
		    ON ws.media_item_id = media_items.id AND ws.user_id = ?
		  LEFT JOIN playback_progress pp
		    ON pp.media_item_id = media_items.id AND pp.user_id = ?
		 WHERE media_items.kind = 'movie'
		   AND `+access.VideoClause("media_items")+`
		 ORDER BY media_items.id DESC
		 LIMIT 20`, user.ID, user.ID, user.ID, user.ID)
	if err != nil {
		log.Printf("library: listar películas recientes: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	recentlyWatched, err := queryHomeItems(r.Context(), a.db, `
		SELECT `+mediaItemColumns+watchedColumn+progressColumn+itemListColumns+`
		  FROM media_items
		  JOIN watch_state ws
		    ON ws.media_item_id = media_items.id AND ws.user_id = ?
		  LEFT JOIN playback_progress pp
		    ON pp.media_item_id = media_items.id AND pp.user_id = ?
		 WHERE media_items.kind = 'movie'
		   AND `+access.VideoClause("media_items")+`
		 ORDER BY ws.watched_at DESC, media_items.id DESC
		 LIMIT 20`, user.ID, user.ID, user.ID, user.ID)
	if err != nil {
		log.Printf("library: listar películas vistas hace poco: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	recentSeries, err := queryRecentSeries(r.Context(), a.db, user.ID, access, 20)
	if err != nil {
		log.Printf("library: listar series recientes: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	nextUp, err := queryHomeNextUp(r.Context(), a.db, user.ID, access, a.collectionMin())
	if err != nil {
		log.Printf("library: listar siguientes episodios: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	watchlist, err := queryHomeList(r.Context(), a.db, user.ID, listWatchlist, access)
	if err != nil {
		log.Printf("library: listar próximas a ver: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}
	favorites, err := queryHomeList(r.Context(), a.db, user.ID, listFavorite, access)
	if err != nil {
		log.Printf("library: listar favoritos: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	var counts homeCounts
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT COALESCE(SUM(CASE WHEN kind = 'movie' AND `+access.VideoClause("media_items")+` THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN kind = 'episode' AND `+access.VideoClause("media_items")+` THEN 1 ELSE 0 END), 0),
		       (SELECT count(*) FROM series s
		         JOIN libraries l ON l.id = s.library_id AND l.kind = 'video'
		        WHERE `+access.Clause("s")+`)
		  FROM media_items`).Scan(&counts.Movies, &counts.Episodes, &counts.Series); err != nil {
		log.Printf("library: contar ítems del portal: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	var hasClips int
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT EXISTS (
			SELECT 1 FROM libraries l
			 WHERE l.kind = 'clips'
			   AND `+access.LibraryClause("l")+`
			   AND EXISTS (SELECT 1 FROM media_items mi WHERE mi.library_id = l.id)
		)`).Scan(&hasClips); err != nil {
		log.Printf("library: comprobar bibliotecas de vídeos: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	var hasMusic int
	if err := a.db.QueryRowContext(r.Context(), `
		SELECT EXISTS (
			SELECT 1 FROM music_tracks mt
			  JOIN libraries l ON l.id = mt.library_id
			 WHERE l.kind = 'music'
			   AND `+access.LibraryClause("l")+`
		)`).Scan(&hasMusic); err != nil {
		log.Printf("library: comprobar bibliotecas de música: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "error interno")
		return
	}

	admin := isAdminRequest(r)
	compactMediaItemListSlice(continueItems, admin)
	compactMediaItemListSlice(nextUp, admin)
	compactMediaItemListSlice(recentMovies, admin)
	compactMediaItemListSlice(recentlyWatched, admin)
	for _, list := range [][]homeListEntry{watchlist, favorites} {
		for i := range list {
			if list[i].Item != nil {
				compactMediaItemList(list[i].Item, admin)
			}
		}
	}

	response := homeResponse{
		Continue:        continueItems,
		NextUp:          nextUp,
		RecentMovies:    recentMovies,
		RecentlyWatched: recentlyWatched,
		RecentSeries:    recentSeries,
		Watchlist:       watchlist,
		Favorites:       favorites,
		HasClips:        hasClips != 0,
		HasMusic:        hasMusic != 0,
		Counts:          counts,
	}
	filterHomeRows(&response, hiddenRows)
	writeJSON(w, http.StatusOK, response)
}

func queryHomeNextUp(
	ctx context.Context,
	db *sql.DB,
	userID int64,
	access libraryAccess,
	minCollectionItems ...int,
) ([]mediaItemDTO, error) {
	minimum := collectionMinimum(minCollectionItems...)
	rows, err := db.QueryContext(ctx, `
		WITH watched AS (
			SELECT mi.series_id AS series_id, MAX(ws.watched_at) AS activity
			  FROM media_items mi
			  JOIN series s ON s.id = mi.series_id AND `+access.Clause("s")+`
			  JOIN watch_state ws
			    ON ws.media_item_id = mi.id AND ws.user_id = ?
			 WHERE mi.series_id IS NOT NULL
			   AND `+access.VideoClause("mi")+`
			 GROUP BY mi.series_id
		),
		last_watched AS (
			SELECT series_id, season AS last_season, episode AS last_episode
			  FROM (
			        SELECT mi.series_id AS series_id, mi.season AS season,
			               mi.episode AS episode,
			               row_number() OVER (
			                   PARTITION BY mi.series_id
			                   ORDER BY ws.watched_at DESC, mi.season DESC,
			                            mi.episode DESC, mi.id DESC
			               ) AS rn
			          FROM media_items mi
			          JOIN series s ON s.id = mi.series_id AND `+access.Clause("s")+`
			          JOIN watch_state ws
			            ON ws.media_item_id = mi.id AND ws.user_id = ?
			         WHERE mi.series_id IS NOT NULL
			           AND mi.season IS NOT NULL AND mi.season > 0
			           AND `+access.VideoClause("mi")+`
			       )
			 WHERE rn = 1
		),
		ranked_progress AS (
			SELECT rp.series_id AS series_id, rp.updated_at AS updated_at,
			       row_number() OVER (
			           PARTITION BY rp.series_id
			           ORDER BY rp.updated_at DESC, rp.media_item_id DESC
			       ) AS rn
			  FROM (
			        SELECT mi.series_id AS series_id, mi.id AS media_item_id,
			               pp.updated_at AS updated_at
			          FROM playback_progress pp
			          JOIN media_items mi ON mi.id = pp.media_item_id
			          JOIN series s ON s.id = mi.series_id AND `+access.Clause("s")+`
			         WHERE pp.user_id = ?
			           AND mi.series_id IS NOT NULL
			           AND `+access.VideoClause("mi")+`
			       ) rp
		),
		latest_watched AS (
			SELECT mi.series_id AS series_id, MAX(ws.watched_at) AS watched_at
			  FROM media_items mi
			  JOIN series s ON s.id = mi.series_id AND `+access.Clause("s")+`
			  JOIN watch_state ws
			    ON ws.media_item_id = mi.id AND ws.user_id = ?
			 WHERE mi.series_id IS NOT NULL
			   AND `+access.VideoClause("mi")+`
			 GROUP BY mi.series_id
		),
		next_episode AS (
			SELECT watched.series_id, watched.activity,
			       COALESCE(
			           (SELECT mi.id
			              FROM media_items mi
			              JOIN series s ON s.id = mi.series_id AND `+access.Clause("s")+`
			             WHERE mi.series_id = watched.series_id
			               AND `+access.VideoClause("mi")+`
			               AND mi.season IS NOT NULL AND mi.season > 0
			               AND lw.last_season IS NOT NULL
			               AND (mi.season > lw.last_season
			                    OR (mi.season = lw.last_season AND mi.episode > lw.last_episode))
			               AND NOT EXISTS (
			                   SELECT 1 FROM watch_state w2
			                    WHERE w2.media_item_id = mi.id AND w2.user_id = ?)
			             ORDER BY mi.season, mi.episode IS NULL, mi.episode, mi.id
			             LIMIT 1),
			           (SELECT mi.id
			              FROM media_items mi
			              JOIN series s ON s.id = mi.series_id AND `+access.Clause("s")+`
			             WHERE mi.series_id = watched.series_id
			               AND `+access.VideoClause("mi")+`
			               AND (mi.season IS NULL OR mi.season > 0)
			               AND NOT EXISTS (
			                   SELECT 1 FROM watch_state w2
			                    WHERE w2.media_item_id = mi.id AND w2.user_id = ?)
			             ORDER BY mi.season IS NULL, mi.season = 0, mi.season,
			                      mi.episode IS NULL, mi.episode, mi.id
			             LIMIT 1)
			       ) AS episode_id
			  FROM watched
			  LEFT JOIN last_watched lw ON lw.series_id = watched.series_id
			 WHERE NOT EXISTS (
			     SELECT 1
			       FROM ranked_progress rp
			       LEFT JOIN latest_watched lw2 ON lw2.series_id = rp.series_id
			      WHERE rp.series_id = watched.series_id
			        AND rp.rn = 1
			        AND rp.updated_at >= COALESCE(lw2.watched_at, ''))
		)
		SELECT series_id, episode_id, activity
		  FROM next_episode
		 WHERE episode_id IS NOT NULL
		 ORDER BY activity DESC, series_id
		 LIMIT 20`, userID, userID, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type nextSeries struct {
		seriesID  int64
		episodeID int64
	}
	next := make([]nextSeries, 0)
	for rows.Next() {
		var item nextSeries
		var activity sql.NullString
		if err := rows.Scan(&item.seriesID, &item.episodeID, &activity); err != nil {
			return nil, err
		}
		next = append(next, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	items := make([]mediaItemDTO, 0, len(next))
	for _, item := range next {
		dto, err := queryMediaItem(ctx, db, item.episodeID, userID, access, minimum)
		if err != nil {
			return nil, err
		}
		items = append(items, dto)
	}
	return items, nil
}

func queryHomeItems(ctx context.Context, db *sql.DB, query string, args ...any) ([]mediaItemDTO, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]mediaItemDTO, 0)
	for rows.Next() {
		item, err := scanItem(rows.Scan)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func queryHomeList(ctx context.Context, db *sql.DB, userID int64, list string, access libraryAccess) ([]homeListEntry, error) {
	items, _, err := queryListItems(ctx, db, userID, list, 20, 0, access)
	if err != nil {
		return nil, err
	}
	series, _, err := queryListSeries(ctx, db, userID, list, 20, 0, access)
	if err != nil {
		return nil, err
	}
	type entry struct {
		addedAt string
		value   homeListEntry
	}
	entries := make([]entry, 0, len(items)+len(series))
	for i := range items {
		item := items[i].Item
		entries = append(entries, entry{
			addedAt: items[i].AddedAt,
			value:   homeListEntry{Kind: "item", Item: &item},
		})
	}
	for i := range series {
		item := series[i].Series
		entries = append(entries, entry{
			addedAt: series[i].AddedAt,
			value:   homeListEntry{Kind: "series", Series: &item},
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].addedAt > entries[j].addedAt
	})
	result := make([]homeListEntry, 0, len(entries))
	for _, item := range entries {
		result = append(result, item.value)
		if len(result) == 20 {
			break
		}
	}
	return result, nil
}
