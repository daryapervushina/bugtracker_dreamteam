CREATE UNIQUE INDEX current_cycle ON work_cycles(ticket_id) WHERE is_current;
