CREATE TRIGGER immutable_review BEFORE UPDATE OR DELETE ON reviews FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
