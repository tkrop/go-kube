package controller_test

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/cache"

	"go.uber.org/mock/gomock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tkrop/go-testing/mock"
	"github.com/tkrop/go-testing/reflect"
	"github.com/tkrop/go-testing/test"

	"github.com/tkrop/go-kube/controller"
)

// TODO: this is an AI generated test that needs to be reviewed and improved.

func pod(name string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "default",
			Name:      name,
		},
	}
}

func CallQueueName(name string) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			Name().Return(name)
	}
}

func CallQueueGet(key string, shutdown bool) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			Get(gomock.Any()).Return(key, shutdown)
	}
}

func CallQueueAdd(key string) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			Add(gomock.Any(), key)
	}
}

func CallQueueAddAfter(key string, delay time.Duration) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			AddAfter(gomock.Any(), key, delay)
	}
}

func CallQueueAddAfterAnyDelay(key string) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			AddAfter(gomock.Any(), key, gomock.Any())
	}
}

func CallQueueRequeue(key string, err error) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			Requeue(gomock.Any(), key).Return(err)
	}
}

func CallQueueDone(key string) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			Done(gomock.Any(), key)
	}
}

func CallQueueForget(key string) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			Forget(gomock.Any(), key)
	}
}

func CallQueueShutDown() mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockQueue[string]).EXPECT().
			ShutDown(gomock.Any())
	}
}

func CallProcessorHandlerNotify(key string) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockHandler[*corev1.Pod]).EXPECT().
			Notify(gomock.Any(), key, gomock.Any())
	}
}

func CallRecorderDoneEvent(
	name string, success bool, start time.Time,
) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockRecorder).EXPECT().
			DoneEvent(ctx, name, success, start)
	}
}

func CallRecorderDoneEventAny(
	name string, success bool,
) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockRecorder).EXPECT().
			DoneEvent(ctx, name, success, gomock.Any())
	}
}

func CallHandlerHandle(
	obj runtime.Object, next *time.Time, err error,
) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockHandler[*corev1.Pod]).EXPECT().
			Handle(gomock.Any(), obj).Return(next, err)
	}
}

func CallHandlerHandleScheduled(
	obj runtime.Object, next time.Time,
) mock.SetupFunc {
	return CallHandlerHandle(obj, &next, nil)
}

func CallHandlerHandlePanic(
	obj runtime.Object, value any,
) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockHandler[*corev1.Pod]).EXPECT().
			Handle(gomock.Any(), obj).
			Do(func(context.Context, runtime.Object) {
				panic(value)
			})
	}
}

func CallIndexerGetByKey(
	key string, obj any, exists bool, err error,
) mock.SetupFunc {
	return func(mocks *mock.Mocks) any {
		return mock.Get(mocks, NewMockIndexer).EXPECT().
			GetByKey(key).Return(obj, exists, err)
	}
}

type newResourceEventHandlerParams struct {
	expectHandler bool
	expectQueue   bool
}

var newResourceEventHandlerTestCases = map[string]newResourceEventHandlerParams{
	"valid-handler-and-queue": {
		expectHandler: true,
		expectQueue:   true,
	},
}

// TODO: test is not really testing anything meaningful yet.
func TestNewResourceEventHandler(t *testing.T) {
	test.Map(t, newResourceEventHandlerTestCases).
		Run(func(t test.Test, _ newResourceEventHandlerParams) {
			// Given
			mocks := mock.NewMocks(t)
			handler := mock.Get(mocks, NewMockHandler[*corev1.Pod])
			queue := mock.Get(mocks, NewMockQueue[string])

			// When
			result := controller.NewResourceEventHandler[*corev1.Pod](
				handler, queue, controller.Delay{})

			// Then
			assert.NotNil(t, result)
		})
}

type onAddParams struct {
	setup  mock.SetupFunc
	delay  controller.Delay
	filter controller.Filter
	obj    any
	isInit bool
}

var onAddTestCases = map[string]onAddParams{
	"valid-object": {
		setup:  mock.Chain(CallQueueAdd("default/test-pod")),
		obj:    pod("test-pod"),
		isInit: false,
	},

	"invalid-object-no-meta": {
		setup:  mock.Chain(CallProcessorHandlerNotify("")),
		obj:    "invalid",
		isInit: false,
	},

	"valid-object-initial-add": {
		setup:  mock.Chain(CallQueueAdd("default/init-pod")),
		obj:    pod("init-pod"),
		isInit: true,
	},

	"filter-passing": {
		setup:  mock.Chain(CallQueueAdd("default/test-pod")),
		filter: Pass(true),
		obj:    pod("test-pod"),
	},

	"filter-dropping": {
		filter: Pass(false),
		obj:    pod("test-pod"),
	},

	"debounce": {
		setup: mock.Chain(
			CallQueueAddAfter("default/test-pod", time.Second)),
		delay: controller.NewDelay(time.Second, 0),
		obj:   pod("test-pod"),
	},
}

func TestOnAdd(t *testing.T) {
	test.Map(t, onAddTestCases).
		Run(func(t test.Test, param onAddParams) {
			// Given
			mocks := mock.NewMocks(t).Expect(param.setup)
			handler := mock.Get(mocks, NewMockHandler[*corev1.Pod])
			queue := mock.Get(mocks, NewMockQueue[string])
			eventHandler := controller.NewResourceEventHandler[*corev1.Pod](
				handler, queue, param.delay, Filters(param.filter)...)

			// When
			eventHandler.OnAdd(param.obj, param.isInit)
		})
}

type onUpdateParams struct {
	setup  mock.SetupFunc
	delay  controller.Delay
	filter controller.Filter
	oldObj any
	newObj any
}

var onUpdateTestCases = map[string]onUpdateParams{
	"valid-update": {
		setup:  mock.Chain(CallQueueAdd("default/updated-pod")),
		oldObj: pod("updated-pod"),
		newObj: pod("updated-pod"),
	},

	"invalid-new-object": {
		setup:  mock.Chain(CallProcessorHandlerNotify("")),
		oldObj: pod("old-pod"),
		newObj: "invalid",
	},

	"filter-drops-resync": {
		filter: controller.ResourceVersionChanged,
		oldObj: NewPod(1, "100"),
		newObj: NewPod(1, "100"),
	},

	"filter-passes-change": {
		setup:  mock.Chain(CallQueueAdd("default/pod")),
		filter: controller.ResourceVersionChanged,
		oldObj: NewPod(1, "100"),
		newObj: NewPod(1, "101"),
	},

	"filter-drops-status-write": {
		filter: controller.GenerationChanged,
		oldObj: NewPod(1, "100"),
		newObj: NewPod(1, "101"),
	},

	// Re-sync events replay the cached resource with an unchanged resource
	// version and are therefore spread over the re-sync window.
	"resync-jitter": {
		setup: mock.Chain(CallQueueAddAfter("default/pod",
			controller.NewDelay(0, time.Minute).Jitter("default/pod"))),
		delay:  controller.NewDelay(0, time.Minute),
		oldObj: NewPod(1, "100"),
		newObj: NewPod(1, "100"),
	},

	"resync-debounced": {
		setup: mock.Chain(
			CallQueueAddAfter("default/pod", time.Second)),
		delay:  controller.NewDelay(time.Second, 0),
		oldObj: NewPod(1, "100"),
		newObj: NewPod(1, "100"),
	},

	"update-debounced": {
		setup: mock.Chain(
			CallQueueAddAfter("default/pod", time.Second)),
		delay:  controller.NewDelay(time.Second, time.Minute),
		oldObj: NewPod(1, "100"),
		newObj: NewPod(1, "101"),
	},

	"resync-without-meta": {
		setup:  mock.Chain(CallQueueAdd("default/updated-pod")),
		delay:  controller.NewDelay(0, time.Minute),
		oldObj: "no-meta",
		newObj: pod("updated-pod"),
	},
}

func TestOnUpdate(t *testing.T) {
	test.Map(t, onUpdateTestCases).
		Run(func(t test.Test, param onUpdateParams) {
			// Given
			mocks := mock.NewMocks(t).Expect(param.setup)
			handler := mock.Get(mocks, NewMockHandler[*corev1.Pod])
			queue := mock.Get(mocks, NewMockQueue[string])
			eventHandler := controller.NewResourceEventHandler[*corev1.Pod](
				handler, queue, param.delay, Filters(param.filter)...)

			// When
			eventHandler.OnUpdate(param.oldObj, param.newObj)
		})
}

type onDeleteParams struct {
	setup  mock.SetupFunc
	delay  controller.Delay
	mark   *corev1.Pod
	obj    any
	filter controller.Filter
}

var onDeleteTestCases = map[string]onDeleteParams{
	"valid-delete": {
		setup: mock.Chain(CallQueueAdd("default/deleted-pod")),
		mark:  pod("deleted-pod"),
		obj:   pod("deleted-pod"),
	},

	"delete-tombstone": {
		setup: mock.Chain(CallQueueAdd("default/pod")),
		mark:  NewPod(1, "100"),
		obj: cache.DeletedFinalStateUnknown{
			Key: "default/pod", Obj: NewPod(1, "100"),
		},
	},

	"invalid-delete-object": {
		setup: mock.Chain(CallProcessorHandlerNotify("")),
		obj:   "invalid",
	},

	"filter-dropping": {
		filter: Pass(false),
		obj:    pod("deleted-pod"),
	},
}

func TestOnDelete(t *testing.T) {
	test.Map(t, onDeleteTestCases).
		Run(func(t test.Test, param onDeleteParams) {
			// Given
			mocks := mock.NewMocks(t).Expect(param.setup)
			handler := mock.Get(mocks, NewMockHandler[*corev1.Pod])
			queue := mock.Get(mocks, NewMockQueue[string])
			tracker := controller.NewSelfWriteTracker(0)
			if param.mark != nil {
				tracker.Mark(param.mark)
			}

			filters := []controller.Filter{tracker.Filter}
			if param.filter != nil {
				filters = append(filters, param.filter)
			}

			eventHandler := controller.NewResourceEventHandler[*corev1.Pod](
				handler, queue, param.delay, filters...)

			// When
			eventHandler.OnDelete(param.obj)

			// Then
			if param.mark != nil {
				result := tracker.Filter(controller.OpUpdate, nil, param.mark)
				assert.True(t, result)
			}
		})
}

type newProcessorParams struct {
	workers int
	expect  int
}

var newProcessorTestCases = map[string]newProcessorParams{
	"with-single-worker": {
		workers: 1,
		expect:  1,
	},

	"with-multiple-workers": {
		workers: 3,
		expect:  3,
	},

	"with-zero-workers": {
		workers: 0,
		expect:  0,
	},

	"with-negative-workers": {
		workers: -1,
		expect:  -1,
	},
}

// TODO: test is not really testing anything meaningful yet.
func TestNewProcessor(t *testing.T) {
	test.Map(t, newProcessorTestCases).
		Run(func(t test.Test, param newProcessorParams) {
			// Given
			mocks := mock.NewMocks(t)
			handler := mock.Get(mocks, NewMockHandler[*corev1.Pod])
			informer := cache.NewSharedIndexInformer(
				&cache.ListWatch{}, &corev1.Pod{}, 0, cache.Indexers{})
			queue := mock.Get(mocks, NewMockQueue[string])
			recorder := mock.Get(mocks, NewMockRecorder)

			// When
			processor := controller.NewProcessor[*corev1.Pod](
				handler, informer, param.workers, queue, recorder)

			// Then
			require.NotNil(t, processor)
			assert.Equal(t, param.expect,
				reflect.NewAccessor(processor).Get("workers"))
		})
}

type runParams struct {
	setup   mock.SetupFunc
	workers int
}

var runTestCases = map[string]runParams{
	"no-workers": {
		setup: mock.Chain(
			CallProcessorHandlerNotify("starting processor"),
			CallProcessorHandlerNotify("stopping processor"),
			CallQueueShutDown(),
		),
		workers: 0,
	},

	"single-worker": {
		setup: mock.Chain(
			CallProcessorHandlerNotify("starting processor"),
			CallQueueGet("worker-1", true),
			CallProcessorHandlerNotify("stopping processor"),
			CallQueueShutDown(),
		),
		workers: 1,
	},

	"multiple-workers": {
		setup: mock.Chain(
			CallProcessorHandlerNotify("starting processor"),
			CallQueueGet("worker-1", true),
			CallQueueGet("worker-2", true),
			CallQueueGet("worker-3", true),
			CallProcessorHandlerNotify("stopping processor"),
			CallQueueShutDown(),
		),
		workers: 3,
	},
}

func TestRun(t *testing.T) {
	test.Map(t, runTestCases).
		Run(func(t test.Test, param runParams) {
			// Given
			mocks := mock.NewMocks(t).Expect(param.setup)
			handler := mock.Get(mocks, NewMockHandler[*corev1.Pod])
			informer := mock.Get(mocks, NewMockSharedIndexInformer)
			indexer := mock.Get(mocks, NewMockIndexer)
			queue := mock.Get(mocks, NewMockQueue[string])
			recorder := mock.Get(mocks, NewMockRecorder)

			informer.EXPECT().GetIndexer().Return(indexer).AnyTimes()

			processor := controller.NewProcessor[*corev1.Pod](
				handler, informer, param.workers, queue, recorder)

			ctx, cancel := context.WithTimeout(
				context.Background(), 100*time.Millisecond)
			defer cancel()

			// When
			processor.Run(ctx)
		})
}

type processParams struct {
	setup        mock.SetupFunc
	withRecorder bool
	withQueue    bool
}

var processTestCases = map[string]processParams{
	"exit-on-shutdown": {
		setup: mock.Chain(
			CallQueueGet("", true)),
		withQueue: true,
	},

	"success-with-recorder": {
		setup: mock.Chain(
			CallQueueGet("default/test-pod", false),
			CallIndexerGetByKey("default/test-pod", pod("test-pod"), true, nil),
			CallHandlerHandle(pod("test-pod"), nil, nil),
			CallQueueForget("default/test-pod"),
			CallQueueName("test-queue"),
			CallRecorderDoneEventAny("test-queue", true),
			CallQueueDone("default/test-pod"),
			CallQueueGet("", true)),
		withRecorder: true,
		withQueue:    true,
	},

	"success-without-recorder": {
		setup: mock.Chain(
			CallQueueGet("default/test-pod", false),
			CallIndexerGetByKey("default/test-pod", pod("test-pod"), true, nil),
			CallHandlerHandle(pod("test-pod"), nil, nil),
			CallQueueForget("default/test-pod"),
			CallQueueDone("default/test-pod"),
			CallQueueGet("", true)),
		withQueue: true,
	},

	"success-with-schedule": {
		setup: mock.Chain(
			CallQueueGet("default/scheduled-pod", false),
			CallIndexerGetByKey("default/scheduled-pod",
				pod("scheduled-pod"), true, nil),
			CallHandlerHandleScheduled(pod("scheduled-pod"), time.Now()),
			CallQueueAddAfterAnyDelay("default/scheduled-pod"),
			CallQueueForget("default/scheduled-pod"),
			CallQueueDone("default/scheduled-pod"),
			CallQueueGet("", true)),
		withQueue: true,
	},

	"indexer-get-error": {
		setup: mock.Chain(
			CallQueueGet("default/error-pod", false),
			CallIndexerGetByKey("default/error-pod", nil, false,
				assert.AnError),
			CallProcessorHandlerNotify("default/error-pod"),
			CallQueueDone("default/error-pod"),
			CallQueueGet("", true)),
		withQueue: true,
	},

	"object-not-exists": {
		setup: mock.Chain(
			CallQueueGet("default/missing-pod", false),
			CallIndexerGetByKey("default/missing-pod", nil, false, nil),
			CallQueueForget("default/missing-pod"),
			CallQueueDone("default/missing-pod"),
			CallQueueGet("", true)),
		withQueue: true,
	},

	"type-assertion-error": {
		setup: mock.Chain(
			CallQueueGet("default/invalid-type", false),
			CallIndexerGetByKey("default/invalid-type",
				"not-a-runtime-object", true, nil),
			CallProcessorHandlerNotify("default/invalid-type"),
			CallQueueDone("default/invalid-type"),
			CallQueueGet("", true)),
		withQueue: true,
	},

	"handler-error-with-requeue": {
		setup: mock.Chain(
			CallQueueGet("default/handler-error", false),
			CallIndexerGetByKey("default/handler-error",
				pod("handler-error"), true, nil),
			CallHandlerHandle(pod("handler-error"), nil, assert.AnError),
			CallQueueRequeue("default/handler-error", nil),
			CallQueueName("test-queue"),
			CallRecorderDoneEventAny("test-queue", false),
			CallQueueDone("default/handler-error"),
			CallQueueGet("", true)),
		withRecorder: true,
		withQueue:    true,
	},

	"handler-error-with-requeue-failure": {
		setup: mock.Chain(
			CallQueueGet("default/requeue-error", false),
			CallIndexerGetByKey("default/requeue-error",
				pod("requeue-error"), true, nil),
			CallHandlerHandle(pod("requeue-error"), nil, assert.AnError),
			CallQueueRequeue("default/requeue-error", assert.AnError),
			CallProcessorHandlerNotify("default/requeue-error"),
			CallQueueName("test-queue"),
			CallRecorderDoneEventAny("test-queue", false),
			CallQueueDone("default/requeue-error"),
			CallQueueGet("", true)),
		withRecorder: true,
		withQueue:    true,
	},

	"handler-panic-recovery": {
		setup: mock.Chain(
			CallQueueGet("default/panic-pod", false),
			CallIndexerGetByKey("default/panic-pod", pod("panic-pod"),
				true, nil),
			CallHandlerHandlePanic(pod("panic-pod"), "handler panic"),
			CallProcessorHandlerNotify("default/panic-pod"),
			CallQueueName("test-queue"),
			CallRecorderDoneEventAny("test-queue", false),
			CallQueueDone("default/panic-pod"),
			CallQueueGet("", true)),
		withRecorder: true,
		withQueue:    true,
	},

	"handler-panic-recovery-error": {
		setup: mock.Chain(
			CallQueueGet("default/error-panic-pod", false),
			CallIndexerGetByKey("default/error-panic-pod",
				pod("error-panic-pod"), true, nil),
			CallHandlerHandlePanic(pod("error-panic-pod"),
				assert.AnError),
			CallProcessorHandlerNotify("default/error-panic-pod"),
			CallQueueName("test-queue"),
			CallRecorderDoneEventAny("test-queue", false),
			CallQueueDone("default/error-panic-pod"),
			CallQueueGet("", true)),
		withRecorder: true,
		withQueue:    true,
	},

	"type-assertion-error-with-recorder": {
		setup: mock.Chain(
			CallQueueGet("default/invalid-type", false),
			CallIndexerGetByKey("default/invalid-type",
				"not-a-runtime-object", true, nil),
			CallProcessorHandlerNotify("default/invalid-type"),
			CallQueueName("test-queue"),
			CallRecorderDoneEventAny("test-queue", false),
			CallQueueDone("default/invalid-type"),
			CallQueueGet("", true)),
		withRecorder: true,
		withQueue:    true,
	},

	"indexer-get-error-with-recorder": {
		setup: mock.Chain(
			CallQueueGet("default/error-pod", false),
			CallIndexerGetByKey("default/error-pod", nil, false,
				assert.AnError),
			CallProcessorHandlerNotify("default/error-pod"),
			CallQueueName("test-queue"),
			CallRecorderDoneEventAny("test-queue", false),
			CallQueueDone("default/error-pod"),
			CallQueueGet("", true)),
		withRecorder: true,
		withQueue:    true,
	},
}

func TestProcess(t *testing.T) {
	test.Map(t, processTestCases).
		Run(func(t test.Test, param processParams) {
			// Given
			mocks := mock.NewMocks(t).Expect(param.setup)
			handler := mock.Get(mocks, NewMockHandler[*corev1.Pod])
			informer := mock.Get(mocks, NewMockSharedIndexInformer)
			indexer := mock.Get(mocks, NewMockIndexer)
			queue := mock.Get(mocks, NewMockQueue[string])
			recorder := mock.Get(mocks, NewMockRecorder)

			informer.EXPECT().GetIndexer().Return(indexer).AnyTimes()

			var processor *controller.Processor[*corev1.Pod]
			if param.withRecorder {
				processor = controller.NewProcessor[*corev1.Pod](
					handler, informer, 1, queue, recorder)
			} else if param.withQueue {
				processor = controller.NewProcessor[*corev1.Pod](
					handler, informer, 1, queue, nil)
			} else {
				processor = controller.NewProcessor[*corev1.Pod](
					handler, informer, 1, nil, nil)
			}

			// When
			processor.Process(ctx)
		})
}
