import asyncio
import json
import logging
import os
import time
import uuid
from typing import Dict, Optional

import nats

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    handlers=[
        logging.StreamHandler(),
        logging.FileHandler("orchestrator.log"),
    ],
)
logger = logging.getLogger("orchestrator")


class Orchestrator:
    def __init__(self, nats_url: str = "nats://localhost:4222", max_retries: int = 3, timeout: int = 30):
        self.nc: Optional[nats.NATS] = None
        self.nats_url = nats_url
        self.results: Dict[str, asyncio.Future] = {}
        self.max_retries = max_retries
        self.timeout = timeout
        self.metrics = {"tasks_submitted": 0, "tasks_completed": 0, "tasks_failed": 0, "tasks_retried": 0}

    async def connect(self):
        self.nc = await nats.connect(self.nats_url)
        await self.nc.subscribe("tasks.response_generated", cb=self.on_response)
        await self.nc.subscribe("tasks.escalated", cb=self.on_escalated)
        await self.nc.subscribe("tasks.classified", cb=self.on_classified)
        await self.nc.subscribe("tasks.kb_found", cb=self.on_kb_found)
        logger.info("Orchestrator connected to NATS and subscribed to topics")

    async def on_classified(self, msg):
        data = json.loads(msg.data.decode())
        logger.info(f"Ticket {data['ticket_id']} classified: {data['category']}/{data['priority']}")
        await self.nc.publish("tasks.kb_search", msg.data)

    async def on_kb_found(self, msg):
        data = json.loads(msg.data.decode())
        logger.info(f"KB search for {data['ticket_id']}: found={data['found']}")
        if data["found"]:
            await self.nc.publish("tasks.response_gen", msg.data)
        else:
            logger.warning(f"No KB articles for {data['ticket_id']}, preparing escalation")

    async def on_response(self, msg):
        data = json.loads(msg.data.decode())
        ticket_id = data["ticket_id"]
        logger.info(f"Response generated for {ticket_id} (confidence={data['confidence']:.2f})")

        if data["requires_review"] or data["confidence"] < 0.7:
            logger.info(f"Ticket {ticket_id} requires escalation (confidence={data['confidence']:.2f})")
            tasks_pending = [t for t, f in self.results.items() if not f.done()]
            for t in tasks_pending:
                if ticket_id in t:
                    self.results[t].set_result(json.dumps(data))
            return

        for tid, future in list(self.results.items()):
            if ticket_id in tid and not future.done():
                future.set_result(json.dumps(data))
                break

    async def on_escalated(self, msg):
        data = json.loads(msg.data.decode())
        logger.info(f"Ticket {data['ticket_id']} escalated: {data['status']} -> {data.get('escalated_to', 'none')}")
        for tid, future in list(self.results.items()):
            if data["ticket_id"] in tid and not future.done():
                future.set_result(json.dumps(data))
                break

    async def process_ticket(self, ticket: dict) -> dict:
        """Обработка тикета с retry до max_retries и таймаутом timeout секунд."""
        ticket_id = ticket.get("id", str(uuid.uuid4()))
        ticket["id"] = ticket_id
        self.metrics["tasks_submitted"] += 1
        result_key = f"ticket_{ticket_id}"
        future = asyncio.Future()
        self.results[result_key] = future

        for attempt in range(1, self.max_retries + 1):
            try:
                logger.info(f"Processing ticket {ticket_id} (attempt {attempt}/{self.max_retries})")
                await self.nc.publish("tasks.classify", json.dumps(ticket).encode())
                result = await asyncio.wait_for(future, timeout=self.timeout)
                self.metrics["tasks_completed"] += 1
                return json.loads(result)
            except asyncio.TimeoutError:
                logger.error(f"Ticket {ticket_id} timeout on attempt {attempt}")
                self.metrics["tasks_retried"] += 1
                if attempt < self.max_retries:
                    future = asyncio.Future()
                    self.results[result_key] = future
                else:
                    self.metrics["tasks_failed"] += 1
                    del self.results[result_key]
                    raise TimeoutError(f"Ticket {ticket_id} failed after {self.max_retries} attempts")
            except Exception as e:
                logger.error(f"Ticket {ticket_id} error: {e}")
                self.metrics["tasks_failed"] += 1
                del self.results[result_key]
                raise

    def get_metrics(self) -> dict:
        return self.metrics

    async def close(self):
        if self.nc:
            await self.nc.close()


async def main():
    orchestrator = Orchestrator()
    await orchestrator.connect()

    test_ticket = {
        "subject": "Не работает интернет",
        "description": "Сбой сетевого подключения после обновления",
        "customer": "ivanov@company.com",
    }

    try:
        result = await orchestrator.process_ticket(test_ticket)
        logger.info(f"Final result: {json.dumps(result, ensure_ascii=False, indent=2)}")
    except Exception as e:
        logger.error(f"Processing failed: {e}")

    logger.info(f"Metrics: {json.dumps(orchestrator.get_metrics())}")
    await orchestrator.close()


if __name__ == "__main__":
    asyncio.run(main())
