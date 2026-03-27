package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/golang/glog"
	clientrunner "github.gatech.edu/cs-epl/clairvoyantedge/pkg/clientrunner"
	"github.gatech.edu/cs-epl/clairvoyantedge/pkg/common"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {

	defer glog.Flush()
	configFile := flag.String("config", "", "required: path to client config file")
	flag.Parse()

	if *configFile == "" {
		fmt.Println("Usage: clientrunner -config <config file>")
		os.Exit(1)
	}

	cfg, err := common.LoadConfig[common.ClientRunnerConfig](*configFile)
	if err != nil {
		glog.Fatalf("Failed to load config: %v", err)
	}

	edgeNodes := common.LoadEdgeNodes(cfg.NodeFile, cfg.ModelPath)
	nodeAddrs := getAllNodeAddrs(cfg.ServerAddr, edgeNodes)
	clock := clientrunner.NewClock(nodeAddrs)
	glog.Infof("Created clock\n")

	clients := initializeClients(cfg, edgeNodes)
	glog.Infof("Created %d clients\n", len(clients))

	// main loop
	start := time.Now()
	for {
		timestamp := clock.AdvanceTime()
		if int(timestamp)%1000 == 0 {
			glog.Infof("current time = %d\n", timestamp)
		}
		wg := new(sync.WaitGroup)
		for _, client := range clients {

			if client.GetStartTime() < timestamp+cfg.UserLeadTime && !client.IsRegistered() {
				client.RegisterWithCloud(cfg.ServerAddr, float64(timestamp))

			} else if !client.IsDone(timestamp) && client.GetStartTime() < timestamp {
				wg.Add(1)
				go func(timestamp float64, client *clientrunner.Client) {
					defer wg.Done()
					clientTimeAdvanced := false
					for {
						clientTimeAdvanced = client.Step(timestamp)
						if clientTimeAdvanced {
							break
						}
					}
				}(timestamp, client)
			}
		}
		wg.Wait()
		if areAllClientsDone(clients, timestamp) {
			break
		}
	}
	fmt.Printf("\nelapsed = %s\n", time.Since(start))

	offloadFile := cfg.OutputFile
	edgeDlFile := cfg.OutputFile + ".edge"
	edgeContactFile := cfg.OutputFile + ".contact"
	edgeUtilityFile := cfg.OutputFile + ".utility"

	offloadHeader := []string{"client,receivedBytesCloud,receivedBytesEdge"}
	dlHeader := []string{"client,edgenode,timestamp,bytes"}
	utilHeader := []string{"client,edgenode,usefulSegCount,uselessSegCount,usefulBytes"}

	offload_f, _ := os.OpenFile(offloadFile, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	edge_f, _ := os.OpenFile(edgeDlFile, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	contact_f, _ := os.OpenFile(edgeContactFile, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	util_f, _ := os.OpenFile(edgeUtilityFile, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)

	// write headers
	writeLogs(offload_f, offloadHeader)
	writeLogs(edge_f, dlHeader)
	writeLogs(contact_f, dlHeader)
	writeLogs(util_f, utilHeader)

	for _, c := range clients {
		line := []string{c.PrintStats()}
		writeLogs(offload_f, line)
		writeLogs(edge_f, c.GetDlLogs())
		writeLogs(contact_f, c.GetContactLogs())
		writeLogs(util_f, c.GetUtilLogs())
	}
}

func getAllNodeAddrs(cloudAddr string, edgeNodes []*common.EdgeNode) []string {
	addrs := make([]string, 0)
	addrs = append(addrs, cloudAddr)

	for _, node := range edgeNodes {
		addrs = append(addrs, node.Address)
	}
	return addrs
}

func areAllClientsDone(clients []*clientrunner.Client, timestamp float64) bool {
	for _, client := range clients {
		if !client.IsDone(timestamp) {
			return false
		}
	}
	return true
}

func getFilesInDir(dirName string) []string {
	files, err := os.ReadDir(dirName)
	if err != nil {
		panic(err)
	}
	fileNames := make([]string, 0)
	for _, file := range files {
		fileNames = append(fileNames, filepath.Join(dirName, file.Name()))
	}
	rand.Shuffle(len(fileNames), func(i, j int) {
		fileNames[i], fileNames[j] = fileNames[j], fileNames[i]
	})
	return fileNames
}

func writeLogs(f *os.File, records []string) {
	for _, record := range records {
		_, err := f.WriteString(record + "\n")
		if err != nil {
			panic(err)
		}
	}
}

/*
All clients in generated routes start at arbitrary time timestamp 400 (seconds in simulation time).
For poisson or uniform arrivals, timestamp is adjusted in this loop.

if number of trajectories is less than num users, cycle through trajectories.
*/
func initializeClients(cfg *common.ClientRunnerConfig, edgeNodes []*common.EdgeNode) []*clientrunner.Client {

	// used for user arrivals
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	clients := make([]*clientrunner.Client, 0)
	var videoId string

	trajectories := getFilesInDir(cfg.TrajectoryDir)
	if len(trajectories) == 0 {
		glog.Fatalf("No trajectories found in %s", cfg.TrajectoryDir)
	}

	if cfg.NumUsers == -1 {
		cfg.NumUsers = len(trajectories)
	}

	var zipf *rand.Zipf
	if cfg.Distribution == "zipf" {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		zipf = rand.NewZipf(r, 1.1, 1, uint64(cfg.NumVideos)-1)
	}

	startTimeOffset := float64(0)

	uniqVideoIds := make(map[string]bool)
	// Print count of uniqVideoIds into a file
	outputFile := cfg.OutputFile + ".uniq_video_count"
	f, err := os.Create(outputFile)
	if err != nil {
		glog.Errorf("Failed to create output file for uniqVideoIds count: %v", err)
	} else {
		_, err := f.WriteString(fmt.Sprintf("%d\n", len(uniqVideoIds)))
		if err != nil {
			glog.Errorf("Failed to write uniqVideoIds count: %v", err)
		}
		f.Close()
	}

	for i := 0; i < cfg.NumUsers; i++ {
		if cfg.Distribution == "zipf" {
			videoId = "video" + strconv.Itoa(int(zipf.Uint64()))
		} else {
			videoId = "video" + strconv.Itoa(rand.Intn(cfg.NumVideos))
		}
		uniqVideoIds[videoId] = true
		video := clientrunner.NewVideo(videoId)
		trajectory := clientrunner.NewTrajectory(trajectories[i%len(trajectories)], startTimeOffset)

		conn, err := grpc.NewClient(cfg.ServerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			glog.Fatalf("did not connect to " + cfg.ServerAddr)
		}
		client := clientrunner.NewClient(
			"user"+strconv.Itoa(i),
			cfg.ServerAddr,
			trajectory,
			edgeNodes,
			video,
			conn,
			cfg.Duration)
		clients = append(clients, client)

		if cfg.UserArrivalMode == common.UserArrivalModePoisson {
			interArrival := math.Round(rnd.ExpFloat64() / cfg.UserArrivalRate)
			startTimeOffset += interArrival
			glog.Infof("startTimeOffset = %f, cfg.Duration = %f, i = %d, cfg.NumUsers = %d", startTimeOffset, cfg.Duration, i, cfg.NumUsers)
			if startTimeOffset < cfg.Duration && i == cfg.NumUsers-1 {
				// we are in duration mode. current cfg.NumUsers is incremented if we have exhaused it.
				cfg.NumUsers += 1
			} // else duration = -1, we run until all clients are done.
		}

	}
	return clients
}
