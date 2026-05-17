import json
import logging
import os
from typing import List

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

from orchestrator.orchestrator import Orchestrator

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("api")

app = FastAPI(title="IT Support Automation API by Sakharova Alexandra")
orchestrator: Orchestrator = None


class TicketRequest(BaseModel):
    subject: str = Field(..., min_length=3, max_length=200)
    description: str = Field(default="", max_length=2000)
    customer: str = Field(..., pattern=r"^[\w\.-]+@[\w\.-]+\.\w+$")


class TicketResponse(BaseModel):
    ticket_id: str
    result: dict


class MetricResponse(BaseModel):
    tasks_submitted: int
    tasks_completed: int
    tasks_failed: int
    tasks_retried: int


@app.on_event("startup")
async def startup():
    global orchestrator
    nats_url = os.getenv("NATS_URL", "nats://localhost:4222")
    orchestrator = Orchestrator(nats_url=nats_url)
    await orchestrator.connect()
    logger.info("API started, orchestrator connected")


@app.on_event("shutdown")
async def shutdown():
    if orchestrator:
        await orchestrator.close()


@app.post("/tickets", response_model=TicketResponse, status_code=201)
async def submit_ticket(ticket: TicketRequest):
    try:
        result = await orchestrator.process_ticket(ticket.model_dump())
        return TicketResponse(ticket_id=result.get("ticket_id", "unknown"), result=result)
    except TimeoutError as e:
        raise HTTPException(status_code=504, detail=str(e))
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@app.get("/metrics", response_model=MetricResponse)
async def get_metrics():
    if not orchestrator:
        raise HTTPException(status_code=503, detail="Orchestrator not initialized")
    return orchestrator.get_metrics()


@app.get("/health")
async def health():
    return {"status": "ok"}
