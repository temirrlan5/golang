import time
from typing import List, Optional
from fastapi import FastAPI, Request, Query
from fastapi.responses import JSONResponse
import asyncpg
import os

DATABASE_URL = os.getenv("DATABASE_URL", "postgresql://myuser:mypassword@localhost:5432/mydb")

app = FastAPI()

@app.on_event("startup")
async def startup():
    app.state.db = await asyncpg.create_pool(DATABASE_URL)

@app.on_event("shutdown")
async def shutdown():
    await app.state.db.close()

@app.get("/users")
async def get_users(
    request: Request,
    city: Optional[str] = Query(None),
    limit: int = Query(10, ge=1),
    offset: int = Query(0, ge=0)
):
    start = time.time()

    base = """
        SELECT u.id, u.name, u.city, COUNT(o.id) AS total_orders
        FROM users u
        LEFT JOIN orders o ON u.id = o.user_id
    """

    where_clauses = []
    args = []

    if city is not None:
        where_clauses.append("u.city = $%d" % (len(args) + 1))
        args.append(city)

    if where_clauses:
        base += " WHERE " + " AND ".join(where_clauses)

    base += " GROUP BY u.id, u.name, u.city"
    base += " ORDER BY total_orders DESC, u.id DESC"

    args.append(limit)
    args.append(offset)
    base += " LIMIT $%d OFFSET $%d" % (len(args)-1, len(args))

    rows = await app.state.db.fetch(base, *args)

    result = [
        {
            "id": r["id"],
            "name": r["name"],
            "city": r["city"],
            "total_orders": int(r["total_orders"])
        } for r in rows
    ]

    qtime_ms = round((time.time() - start) * 1000, 2)
    headers = {"X-Query-Time": f"{qtime_ms} ms"}

    return JSONResponse(content=result, headers=headers)
