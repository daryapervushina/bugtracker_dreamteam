CREATE TRIGGER immutable_change_link BEFORE UPDATE OR DELETE ON change_links FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
