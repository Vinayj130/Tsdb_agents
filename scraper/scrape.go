package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	"gopkg.in/yaml.v3"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// Config holds the scraping configuration
type Config struct {
	ScrapeInterval time.Duration `yaml:"scrape_interval"`
	ScrapeTimeout  time.Duration `yaml:"scrape_timeout"`
}

// PodMetric holds the scraped metrics
type PodMetric struct {
	PodName   string
	Namespace string
	Metrics   string
}

func loadConfig(path string) (*Config, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func main() {
	configPath := "tsdb-scrape-config.yaml"
	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}
	log.Printf("Loaded config: %+v\n", cfg)

	// Create Kubernetes client using in-cluster config
	kubeConfig, err := rest.InClusterConfig()
	if err != nil {
		log.Fatalf("Failed to create in-cluster config: %v", err)
	}

	clientset, err := kubernetes.NewForConfig(kubeConfig)
	if err != nil {
		log.Fatalf("Failed to create Kubernetes client: %v", err)
	}

	ticker := time.NewTicker(cfg.ScrapeInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Println("Starting scrape cycle...")
			scrapePods(clientset, cfg)
		}
	}
}

func scrapePods(clientset *kubernetes.Clientset, cfg *Config) {
	pods, err := clientset.CoreV1().Pods("").List(context.Background(), metav1.ListOptions{})
	if err != nil {
		log.Printf("Error listing pods: %v", err)
		return
	}

	for _, pod := range pods.Items {
		if pod.Status.Phase != v1.PodRunning {
			continue
		}
		if !shouldScrapePod(&pod) {
			continue
		}
		endpoint := getScrapeEndpoint(&pod)
		if endpoint == "" {
			continue
		}
		go scrapePod(&pod, endpoint, cfg.ScrapeTimeout)
	}
}

func shouldScrapePod(pod *v1.Pod) bool {
	val, ok := pod.Annotations["prometheus.io/scrape"]
	return ok && val == "true"
}

func getScrapeEndpoint(pod *v1.Pod) string {
	path := pod.Annotations["prometheus.io/path"]
	if path == "" {
		path = "/metrics"
	}
	port := pod.Annotations["prometheus.io/port"]
	if port == "" {
		log.Printf("Pod %s/%s missing prometheus.io/port annotation", pod.Namespace, pod.Name)
		return ""
	}
	return fmt.Sprintf("http://%s:%s%s", pod.Status.PodIP, port, path)
}

func scrapePod(pod *v1.Pod, endpoint string, timeout time.Duration) {
	client := http.Client{
		Timeout: timeout,
	}
	resp, err := client.Get(endpoint)
	if err != nil {
		log.Printf("Error scraping %s/%s: %v", pod.Namespace, pod.Name, err)
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response from %s/%s: %v", pod.Namespace, pod.Name, err)
		return
	}

	metric := PodMetric{
		PodName:   pod.Name,
		Namespace: pod.Namespace,
		Metrics:   string(body),
	}

	pushMetric(metric)
}

func pushMetric(metric PodMetric) {
	// TODO: Replace this with real logic to send to your TSDB backend
	log.Printf("Pushed metrics from pod %s/%s", metric.Namespace, metric.PodName)
}
