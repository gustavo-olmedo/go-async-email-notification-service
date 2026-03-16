output "main_queue_url" {
  value = aws_sqs_queue.main.url
}

output "retry_queue_url" {
  value = aws_sqs_queue.retry.url
}

output "dlq_queue_url" {
  value = aws_sqs_queue.dlq.url
}